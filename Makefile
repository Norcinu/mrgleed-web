-include Makefile.local

APP_NAME	?= mrgleed-app
PORT		?= 5001
COMMIT   := $(shell git describe --always --dirty 2>/dev/null || echo unknown)
LDFLAGS  := -X main.commitHash=$(COMMIT)


.PHONY: dev check build clean dry-run deploy restart status logs

dev:
	PORT=$(PORT) go run -ldflags "$(LDFLAGS)" .

check:
	go vet ./...

build: check
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(APP_NAME) .

clean:
	rm -f $(APP_NAME)

dry-run: build
	rsync -avzn --include="$(APP_NAME)" --include="static/***" --include="templates/***" --exclude="*" ./ $(DEPLOY_HOST):$(APP_DIR)/

deploy: build
	rsync -avz --include="$(APP_NAME)" --include="static/***" --include="templates/***" --exclude="*" ./ $(DEPLOY_HOST):$(APP_DIR)/
	ssh $(DEPLOY_HOST) "sudo -n /usr/bin/systemctl restart $(SERVICE) && systemctl is-active $(SERVICE)"
	@sleep 1 && curl -sI $(LIVE_URL) | head -n 5

restart:
	ssh $(DEPLOY_HOST) "sudo -n /usr/bin/systemctl restart $(SERVICE) && systemctl is-active $(SERVICE)"

status:
	ssh $(DEPLOY_HOST) "systemctl status $(SERVICE) --no-pager"

logs:
	ssh $(DEPLOY_HOST) "journalctl -u $(SERVICE) -n 50 --no-pager"
