//go:build darwin || linux

package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

const (
	// Reviewed initial total state/artifact soft limit.
	TotalSoftLimit    int64 = 2 << 30
	maxInventory            = 32768
	maxInventoryDepth       = 32
	// Conservative additional per-object allowance, not a proof of actual
	// filesystem metadata allocation (clone/snapshot accounting is external).
	objectAllowance int64 = 64 << 10
)

var (
	ErrCapacity     = errors.New("owned storage reservation exceeds soft cap")
	ErrCapacityHold = errors.New("owned storage observation or reconciliation unresolved")
)

// Inventory counts every observed object in one exclusive physical tree,
// including the DB, journal, cache, stage and private copies. Apparent and
// allocated bytes remain separate; Charged uses max(size, blocks*512) per
// object, so sparse files cannot make a reservation artificially cheap.
// This does NOT account for unrelated FS activity or hidden filesystem CoW.
type Inventory struct {
	Objects                     int
	Logical, Allocated, Charged int64
}

// Budget is the single trusted state owner's shared admission object. All
// owned writable paths must lie below this one physical root, which must
// remain private and exclusively controlled (no hostile same-UID actors).
// Reservations are conservative; existing active reservations may be charged
// again in the physical inventory. This is an observed soft limit, not a quota.
type Budget struct{ *budgetState }
type budgetState struct {
	root            *os.Root
	lock            *os.File
	directory       string
	dev             uint64
	limit, block    int64
	mu              sync.Mutex
	reserved        int64
	reservedObjects int
	held, closed    bool
}

func NewBudget(directory string, limit int64) (*Budget, error) {
	if limit <= 0 || limit > TotalSoftLimit || !filepath.IsAbs(directory) || filepath.Clean(directory) != directory {
		return nil, ErrCapacity
	}
	physical, err := filepath.EvalSymlinks(directory)
	if err != nil || physical != directory {
		return nil, fmt.Errorf("%w: require absolute physical root", ErrCapacityHold)
	}
	info, err := os.Lstat(directory)
	if err != nil {
		return nil, err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm()&0077 != 0 || stat.Uid != uint32(os.Geteuid()) {
		return nil, ErrCapacityHold
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(directory, &fs); err != nil {
		return nil, err
	}
	block := int64(fs.Bsize)
	if block <= 0 || block > objectAllowance {
		return nil, ErrCapacityHold
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	b := &Budget{&budgetState{root: root, directory: directory, dev: uint64(stat.Dev), block: block, limit: limit}}
	// Preflight before even creating the persistent owner lock; repeat
	// under lock so competing budget owners cannot overbook this root.
	inv, err := b.inventory(context.Background())
	if err != nil || inv.Charged > limit {
		_ = root.Close()
		return nil, errors.Join(err, ErrCapacity)
	}
	if _, e := root.Lstat("capacity.owner.lock"); errors.Is(e, os.ErrNotExist) {
		if objectAllowance > limit-inv.Charged || inv.Objects >= maxInventory {
			_ = root.Close()
			return nil, ErrCapacity
		}
	} else if e != nil {
		_ = root.Close()
		return nil, e
	}
	lock, err := root.OpenFile("capacity.owner.lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		_ = root.Close()
		return nil, err
	}
	info, err = lock.Stat()
	if err != nil {
		_ = lock.Close()
		_ = root.Close()
		return nil, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || st.Nlink != 1 || st.Uid != uint32(os.Geteuid()) || uint64(st.Dev) != b.dev {
		_ = lock.Close()
		_ = root.Close()
		return nil, ErrCapacityHold
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lock.Close()
		_ = root.Close()
		return nil, errors.Join(ErrCapacityHold, err)
	}
	b.lock = lock
	inv, err = b.inventory(context.Background())
	if err != nil || inv.Charged > limit {
		_ = b.closeOwner()
		return nil, errors.Join(err, ErrCapacity)
	}
	return b, nil
}

// Covered refuses destination paths outside the independently provisioned
// physical root; no lexical alias or missing path grants new allocation rights.
func (b *Budget) Covered(directory string) bool {
	if b == nil || b.budgetState == nil || !filepath.IsAbs(directory) || filepath.Clean(directory) != directory {
		return false
	}
	rel, err := filepath.Rel(b.directory, directory)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	physical, err := filepath.EvalSymlinks(directory)
	if err != nil || physical != directory {
		return false
	}
	fi, err := os.Lstat(directory)
	if err != nil {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	return ok && fi.IsDir() && fi.Mode().Perm()&0077 == 0 && st.Uid == uint32(os.Geteuid()) && uint64(st.Dev) == b.dev
}

func (b *Budget) Close() error {
	if b == nil || b.budgetState == nil {
		return ErrCapacityHold
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.reserved != 0 || b.held {
		return ErrCapacityHold
	}
	return b.closeOwner()
}

// RetireAfterQuiescence never resumes a held owner or restores a reservation.
// The independent lifecycle owner must first prove that all writers, readers
// and their descendants are stopped, then close this owner and use full fresh
// physical inventory and database reconciliation to start a new one. This
// method does not grant cleanup authority or infer it from numbers/PIDs.
func (b *Budget) RetireAfterQuiescence() error {
	if b == nil || b.budgetState == nil {
		return ErrCapacityHold
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.held {
		return ErrCapacityHold
	}
	return b.closeOwner()
}

func (b *Budget) closeOwner() error {
	if b.closed {
		return nil
	}
	b.closed = true
	return errors.Join(syscall.Flock(int(b.lock.Fd()), syscall.LOCK_UN), b.lock.Close(), b.root.Close())
}

func (b *Budget) Observe(ctx context.Context) (Inventory, error) {
	if b == nil || b.budgetState == nil {
		return Inventory{}, ErrCapacityHold
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return Inventory{}, ErrCapacityHold
	}
	i, err := b.inventory(ctx)
	if err != nil || i.Charged > b.limit {
		b.held = true
		return i, errors.Join(err, ErrCapacityHold)
	}
	if b.held {
		return i, ErrCapacityHold
	}
	return i, nil
}

func (b *Budget) inventory(ctx context.Context) (Inventory, error) {
	var out Inventory
	charge := func(info os.FileInfo) error {
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok || st.Uid != uint32(os.Geteuid()) || uint64(st.Dev) != b.dev || (!info.IsDir() && (!info.Mode().IsRegular() || st.Nlink != 1)) ||
			info.IsDir() && info.Mode().Perm()&0077 != 0 || info.Size() < 0 || st.Blocks < 0 || uint64(st.Blocks) > uint64(TotalSoftLimit)*4 {
			return fmt.Errorf("%w: inventory alias, type, owner or size", ErrCapacityHold)
		}
		l := info.Size()
		a := int64(st.Blocks) * 512
		c := max(l, a)
		// Bounded overflow-safe sums. An enormous object is a hard refusal
		// rather than an unbounded traversal or wrapped positive capacity.
		if out.Objects >= maxInventory || l > 1<<50-out.Logical || a > 1<<50-out.Allocated || c > 1<<50-out.Charged {
			return ErrCapacityHold
		}
		out.Objects++
		out.Logical += l
		out.Allocated += a
		out.Charged += c
		return nil
	}
	var walk func(string, int) error
	walk = func(p string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if depth > maxInventoryDepth {
			return ErrCapacityHold
		}
		f, err := b.root.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return err
		}
		if err := charge(info); err != nil {
			return err
		}
		if !info.IsDir() {
			return ErrCapacityHold
		}
		for {
			es, readErr := f.ReadDir(64)
			for _, e := range es {
				if err := ctx.Err(); err != nil {
					return err
				}
				next := filepath.Join(p, e.Name())
				info, err := b.root.Lstat(next)
				if err != nil {
					return err
				}
				if info.IsDir() {
					if err := walk(next, depth+1); err != nil {
						return err
					}
				} else if err := charge(info); err != nil {
					return err
				}
			}
			if errors.Is(readErr, io.EOF) {
				return nil
			}
			if readErr != nil {
				return readErr
			}
			if len(es) == 0 {
				return ErrCapacityHold
			}
		}
	}
	err := walk(".", 0)
	return out, err
}

// Allocation describes maximum additional bytes per possible new or growing
// file, plus any new directories. For SQLite include DB growth, rollback
// journal envelope and temporary-copy bytes; caller must independently bound
// the operation. Zero-byte objects still reserve metadata allowance.
type Allocation struct {
	Files       []int64
	Directories int
}
type Permit struct {
	b     *Budget
	state *permitState // value copies share one consumption state under b.mu
}
type permitState struct {
	amount  int64
	objects int
	done    bool
}

func (b *Budget) Reserve(ctx context.Context, a Allocation) (*Permit, error) {
	if b == nil || b.budgetState == nil {
		return nil, ErrCapacityHold
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || b.held {
		return nil, ErrCapacityHold
	}
	if a.Directories < 0 || a.Directories > maxInventory || len(a.Files) > maxInventory-a.Directories || len(a.Files)+a.Directories == 0 {
		return nil, ErrCapacity
	}
	amount := int64(a.Directories) * objectAllowance
	for _, f := range a.Files {
		if f < 0 || f > b.limit {
			return nil, ErrCapacity
		}
		rounded := ((f+b.block-1)/b.block)*b.block + objectAllowance
		if rounded > b.limit-amount {
			return nil, ErrCapacity
		}
		amount += rounded
	}
	inv, err := b.inventory(ctx)
	if err != nil || inv.Charged > b.limit {
		b.held = true
		return nil, errors.Join(err, ErrCapacityHold)
	}
	objects := len(a.Files) + a.Directories
	if amount > b.limit-inv.Charged-b.reserved || objects > maxInventory-inv.Objects-b.reservedObjects {
		return nil, ErrCapacity
	}
	b.reserved += amount
	b.reservedObjects += objects
	return &Permit{b: b, state: &permitState{amount: amount, objects: objects}}, nil
}

// Finish may be used only after the operation's physical writes/copies and
// cleanup have stopped. Unknown descendants or writer state must use Hold;
// neither a timeout nor an error proves cleanup. Post-observation failure
// prevents new reservations and cannot confer admission.
func (p *Permit) Finish(ctx context.Context) (Inventory, error) {
	if p == nil || p.b == nil || p.state == nil {
		return Inventory{}, ErrCapacityHold
	}
	b := p.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if p.state.done || b.closed {
		return Inventory{}, ErrCapacityHold
	}
	p.state.done = true
	b.reserved -= p.state.amount
	b.reservedObjects -= p.state.objects
	inv, err := b.inventory(ctx)
	if err != nil || inv.Charged > b.limit {
		b.held = true
		return inv, errors.Join(err, ErrCapacityHold)
	}
	if b.held {
		return inv, ErrCapacityHold
	}
	return inv, nil
}

// Hold refuses future admission even if numbers looked small when inspected.
// It explicitly retains the unresolved reservation until independent external
// reconciliation; do not reuse this owner or infer cleanup from a saved PID.
func (p *Permit) Hold() {
	if p == nil || p.b == nil || p.state == nil {
		return
	}
	b := p.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if !p.state.done {
		b.held = true
	}
}
