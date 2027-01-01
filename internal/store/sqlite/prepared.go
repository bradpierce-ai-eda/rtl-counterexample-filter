package sqlite

import (
	"context"
	"database/sql"
	"errors"
)

// Prepared is immutable fixture metadata, not a qualified prepared RTL model.
type Prepared struct {
	Key, Descriptor, State string
	Generation             int64
	Model, Mapping         Artifact
}

type leaseKey struct {
	key        string
	generation int64
}

func readPrepared(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, key string) (Prepared, error) {
	var p Prepared
	err := q.QueryRowContext(ctx, `SELECT p.prep_key,p.descriptor,p.state,p.generation,
coalesce(p.model_digest,''),coalesce(m.bytes,0),coalesce(p.mapping_digest,''),coalesce(a.bytes,0)
FROM prepared p LEFT JOIN artifacts m ON p.model_digest=m.digest
LEFT JOIN artifacts a ON p.mapping_digest=a.digest WHERE p.prep_key=?`, key).
		Scan(&p.Key, &p.Descriptor, &p.State, &p.Generation, &p.Model.Digest, &p.Model.Bytes, &p.Mapping.Digest, &p.Mapping.Bytes)
	return p, err
}

// Claim returns a newly allocated producer generation only if no active build
// or ready entry exists. Invalid generations cannot be reused. On restart the
// consumer must reconcile unfinished generations before admitting new work.
func (s *Store) Claim(ctx context.Context, key, descriptor string) (Prepared, bool, error) {
	if len(descriptor) > 1<<20 || key != digest("rtlfilter.prep/1\n"+descriptor) {
		return Prepared{}, false, errors.New("prep key/descriptor mismatch")
	}
	unlock, err := s.enter(ctx)
	if err != nil {
		return Prepared{}, false, err
	}
	defer unlock()
	var p Prepared
	var admitted bool
	err = s.tx(ctx, func(tx *sql.Tx) error {
		current, err := readPrepared(ctx, tx, key)
		if err == nil {
			if current.Descriptor != descriptor {
				return errors.New("conflicting prep descriptor")
			}
			if current.State != "invalid" {
				p = current
				return nil
			}
			if s.leases[leaseKey{key, current.Generation}] != 0 {
				return errors.New("prior generation has live readers")
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var generation int64
		if err := tx.QueryRowContext(ctx, "UPDATE generation SET last=last+1 WHERE singleton=1 RETURNING last").Scan(&generation); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO prepared (prep_key,descriptor,generation,state) VALUES(?,?,?,'building')
ON CONFLICT(prep_key) DO UPDATE SET generation=excluded.generation,state='building',model_digest=NULL,mapping_digest=NULL`, key, descriptor, generation)
		if err != nil {
			return err
		}
		if err := checkPreparedBound(ctx, tx, s.preparedEntries, s.preparedBytes); err != nil {
			return err
		}
		p = Prepared{Key: key, Descriptor: descriptor, Generation: generation, State: "building"}
		admitted = true
		return nil
	})
	if err != nil {
		return Prepared{}, false, err
	}
	return p, admitted, nil
}

// PublishPrepared records a fixture entry only for the still-current producer.
// Caller verifies published bytes, complete format and model/descriptor mapping.
func (s *Store) PublishPrepared(ctx context.Context, p Prepared, model, mapping Artifact) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	return s.tx(ctx, func(tx *sql.Tx) error {
		current, err := readPrepared(ctx, tx, p.Key)
		if err != nil {
			return err
		}
		if current.Generation != p.Generation || current.Descriptor != p.Descriptor {
			return errors.New("stale producer")
		}
		if current.State == "ready" {
			if current.Model == model && current.Mapping == mapping {
				return nil
			}
			return errors.New("conflicting ready publication")
		}
		if current.State != "building" {
			return errors.New("revoked producer")
		}
		if err := insertArtifact(ctx, tx, model, 16<<20); err != nil {
			return err
		}
		if err := insertArtifact(ctx, tx, mapping, 1<<20); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE prepared SET state='ready',model_digest=?,mapping_digest=? WHERE prep_key=? AND generation=?", model.Digest, mapping.Digest, p.Key, p.Generation)
		if err != nil {
			return err
		}
		return checkPreparedBound(ctx, tx, s.preparedEntries, s.preparedBytes)
	})
}

func (s *Store) Revoke(ctx context.Context, p Prepared) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	res, err := s.conn.ExecContext(ctx, "UPDATE prepared SET state='invalid' WHERE prep_key=? AND generation=? AND state!='invalid'", p.Key, p.Generation)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("stale or invalid generation")
	}
	return nil
}

// Lease keeps the current metadata generation from managed eviction while a
// verified private model is being copied or consumed. It is not a filesystem
// integrity proof. No saved lease re-establishes process safety after a crash.
type Lease struct {
	owner    *Store
	key      leaseKey
	released bool
}

func (s *Store) Acquire(ctx context.Context, key string) (Prepared, *Lease, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return Prepared{}, nil, err
	}
	defer unlock()
	p, err := readPrepared(ctx, s.conn, key)
	if err != nil {
		return Prepared{}, nil, err
	}
	if p.State != "ready" {
		return Prepared{}, nil, errors.New("prepared generation not ready")
	}
	k := leaseKey{p.Key, p.Generation}
	s.leases[k]++
	lease := &Lease{owner: s, key: k}
	s.activeLeases[lease] = struct{}{}
	return p, lease, nil
}

func (l *Lease) Release(ctx context.Context) error {
	s := l.owner
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if _, active := s.activeLeases[l]; !active || l.released || s.leases[l.key] == 0 {
		return errors.New("lease already released")
	}
	s.leases[l.key]--
	if s.leases[l.key] == 0 {
		delete(s.leases, l.key)
	}
	delete(s.activeLeases, l)
	l.released = true
	return nil
}

// EvictMetadata cannot remove essential evidence files; physical artifact
// cleanup intentionally remains a separate, not yet qualified operation.
func (s *Store) EvictMetadata(ctx context.Context, p Prepared) error {
	unlock, err := s.enter(ctx)
	if err != nil {
		return err
	}
	defer unlock()
	if s.leases[leaseKey{p.Key, p.Generation}] != 0 {
		return errors.New("live reader prevents eviction")
	}
	res, err := s.conn.ExecContext(ctx, "DELETE FROM prepared WHERE prep_key=? AND generation=? AND state!='building'", p.Key, p.Generation)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("active or stale generation")
	}
	return nil
}

const preparedMaxEntries = 8192
const preparedMaxBytes = 512 << 20

// PreparedUsage counts distinct referenced bytes, not private loaded model
// memory, unreferenced artifact bytes or aggregate filesystem consumption.
// The coordinator must still enforce broader storage/staging/worker limits.
type PreparedUsage struct {
	Entries int
	Bytes   int64
}

func preparedUsage(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) (PreparedUsage, error) {
	var u PreparedUsage
	err := q.QueryRowContext(ctx, `SELECT
(SELECT count(*) FROM prepared),
(SELECT coalesce(sum(bytes),0) FROM artifacts WHERE digest IN (
 SELECT model_digest FROM prepared UNION SELECT mapping_digest FROM prepared))`).Scan(&u.Entries, &u.Bytes)
	return u, err
}

func checkPreparedBound(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, maxEntries int, maxBytes int64) error {
	u, err := preparedUsage(ctx, q)
	if err != nil {
		return err
	}
	if u.Entries > maxEntries || u.Bytes > maxBytes {
		return errors.New("prepared metadata or referenced-byte capacity exceeded")
	}
	return nil
}

func (s *Store) PreparedUsage(ctx context.Context) (PreparedUsage, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return PreparedUsage{}, err
	}
	defer unlock()
	return preparedUsage(ctx, s.conn)
}

// ReconcileInterruptedBuilds is for quiescent restart only, after the caller
// independently establishes that no previous producer or reader survives.
// It never infers death from durable rows. All unfinished tokens are revoked
// without moving the generation counter backwards; ready entries remain
// subject to separate actual artifact integrity/readback before use.
func (s *Store) ReconcileInterruptedBuilds(ctx context.Context) (int64, error) {
	unlock, err := s.enter(ctx)
	if err != nil {
		return 0, err
	}
	defer unlock()
	if len(s.activeLeases) != 0 {
		return 0, errors.New("producer recovery refused with live readers")
	}
	res, err := s.conn.ExecContext(ctx, "UPDATE prepared SET state='invalid' WHERE state='building'")
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
