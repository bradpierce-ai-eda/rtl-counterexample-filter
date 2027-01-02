# Thin reviewed Make entry point. Task owns workflow commands.
.DEFAULT_GOAL := help
.NOTPARALLEL:
goals := help check build test test-portable demo clean
allowed := install-task $(goals)

ifneq ($(words $(MAKECMDGOALS)),0)
ifneq ($(words $(MAKECMDGOALS)),1)
$(error Request exactly one reviewed goal; unsupported arguments need a reviewed entry route)
endif
ifneq ($(filter-out $(allowed),$(MAKECMDGOALS)),)
$(error Unknown goal: $(MAKECMDGOALS))
endif
endif
ifneq ($(strip $(MAKEOVERRIDES)),)
$(error Make command-line variable overrides are not supported; select pinned Go via PATH)
endif

.PHONY: $(allowed)
install-task:
	@sh tools/task-entry.sh install-task

$(goals):
	@sh tools/task-entry.sh "$@"
