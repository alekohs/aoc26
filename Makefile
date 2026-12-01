.PHONY: help run
TEST ?= all

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

run: ## Run a day, e.g. make run DAY=day1
	@go run . $(DAY)

test: ## Run all tests or a specific one with TEST=./day1
	@if [ "${TEST}" = "all" ]; then \
		echo "Run all tests"; \
		go test ./...; \
	else \
		echo "Run ${TEST} tests"; \
		go test "${TEST}"; \
	fi
