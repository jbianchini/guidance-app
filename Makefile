.PHONY: doctor test test-go test-py test-fe smoke pull-model run-backend run-perception dev

doctor:
	cd backend && go run ./cmd/doctor

test: test-go test-py test-fe

test-go:
	cd backend && go test ./... -v

test-py:
	cd perception && python3 -m unittest discover -s tests -v

test-fe:
	cd frontend && npm test

smoke:
	./scripts/smoke-test.sh

pull-model:
	./scripts/pull-model.sh

run-backend:
	cd backend && go run ./cmd/server

run-perception:
	cd perception && python3 -m app.main

dev:
	./scripts/dev.sh
