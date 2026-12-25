.PHONY: run engine renderer test build check stop dyadic-lab dyadic-test dyadic-experiment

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

DYADIC_SCENARIO ?= d06_free_evolution
DYADIC_DAYS ?= 30
DYADIC_SAMPLES ?= 1

dyadic-lab:
	cd engine && go run ./cmd/dyadiclab --scenario "$(DYADIC_SCENARIO)" --days $(DYADIC_DAYS) --seed $(SEED) --samples $(DYADIC_SAMPLES) --report-dir ../reports/dyadic

dyadic-test:
	cd engine && go test -v -race ./internal/dyadiclab/...

dyadic-experiment:
	cd engine && go run ./cmd/dyadiclab --scenario d01_mutual_attraction --days 30 --seed $(SEED) --samples 10 --report-dir ../reports/dyadic
	cd engine && go run ./cmd/dyadiclab --scenario d02_unrequited_attraction --days 30 --seed $(SEED) --samples 10 --report-dir ../reports/dyadic
	cd engine && go run ./cmd/dyadiclab --scenario d03_romantic_sexual_split --days 30 --seed $(SEED) --samples 10 --report-dir ../reports/dyadic
	cd engine && go run ./cmd/dyadiclab --scenario d04_approach_avoidance --days 30 --seed $(SEED) --samples 10 --report-dir ../reports/dyadic
	cd engine && go run ./cmd/dyadiclab --scenario d05_rejection_learning --days 30 --seed $(SEED) --samples 10 --report-dir ../reports/dyadic
	cd engine && go run ./cmd/dyadiclab --scenario d06_free_evolution --days 30 --seed $(SEED) --samples 30 --report-dir ../reports/dyadic
