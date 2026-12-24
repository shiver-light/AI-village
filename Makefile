.PHONY: run engine renderer test build check stop

check:
	./scripts/check-env.sh

build:
	cd engine && go build -o bin/simulator ./cmd/simulator

engine:
	./scripts/start-engine.sh

renderer:
	./scripts/start-renderer.sh

run:
	./scripts/start.sh

stop:
	./scripts/stop.sh

test:
	./scripts/test.sh

DAYS ?= 7
SEED ?= 20261224
PSYCHOLOGY ?= true
SCENARIO ?=
SAMPLES ?= 100

simulate:
	cd engine && go run ./cmd/simulator --root .. --headless --days $(DAYS) --seed $(SEED) --psychology=$(PSYCHOLOGY) --report-dir ../reports/run-$(SEED)-$(DAYS)-psych_$(PSYCHOLOGY)

psychology-test:
	cd engine && go test -v ./tests -run TestPsych

psychology-experiment:
	cd engine && go run ./cmd/simulator --root .. --psych-experiment --scenario "$(SCENARIO)" --samples $(SAMPLES) --seed $(SEED)

psychology-ablation:
	cd engine && go run ./cmd/simulator --root .. --psych-experiment --scenario "ablation" --samples $(SAMPLES) --seed $(SEED)
