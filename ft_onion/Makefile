.PHONY: test
test:
	./utils.sh -c

.PHONY: test-down
test-down: docker compose -f .test/docker-compose.testing.yml down

.PHONY: run
run:
	./utils.sh -g -s
	docker compose up --build -d
	./utils.sh -h

.PHONY: down
down: docker compose down --remove-orphans -v