APP_NAME=mykola-miniapp
BUILD_DIR=bin
BINARY=$(BUILD_DIR)/$(APP_NAME)
SERVICE_NAME=mykola-miniapp
STATICCHECK=honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK=golang.org/x/vuln/cmd/govulncheck@v1.11.0

.PHONY: help frontend build run dev fmt lint test check deploy restart status logs clean server-check server-install

help:
	@echo "make build           - build the page and the Go app"
	@echo "make run             - build and run locally"
	@echo "make dev             - page with hot reload, data from the running service"
	@echo "make fmt             - format the code"
	@echo "make check           - all linters and tests, same as CI"
	@echo "make deploy          - git pull, build, restart the service"
	@echo "make status, logs    - service state and log"
	@echo "make clean           - delete build artifacts"
	@echo "make server-install  - install server scripts and systemd units"

frontend:
	cd frontend && npm ci && npm run build

build: frontend
	CGO_ENABLED=1 go build -o $(BINARY) ./cmd/mykola-miniapp

run: build
	$(BINARY)

dev:
	cd frontend && npm run dev

fmt:
	gofmt -w cmd internal
	cd frontend && npm run format

lint:
	test -z "$$(gofmt -l cmd internal)"
	go vet ./...
	go run $(STATICCHECK) ./...
	go run $(GOVULNCHECK) ./...
	cd frontend && npm run lint

test:
	go test -race ./...
	cd frontend && npm test

check: lint test server-check

deploy:
	git pull --ff-only
	$(MAKE) build
	$(MAKE) restart
	sleep 2
	$(MAKE) status

restart:
	sudo systemctl restart $(SERVICE_NAME)

status:
	systemctl status $(SERVICE_NAME) --no-pager

logs:
	sudo journalctl -u $(SERVICE_NAME) -f

clean:
	rm -rf $(BUILD_DIR)
	rm -rf internal/web/dist

server-check:
	python3 -c "import ast; ast.parse(open('server/set-telegram-token').read())"
	for f in server/scripts/*.sh; do bash -n $$f || exit 1; done
	python3 -c "import ast; ast.parse(open('server/scripts/mykola-backup').read())"
	python3 -B server/tests/test_diskwatch.py

server-install: server-check
	sudo install -o root -g root -m 755 server/scripts/*.sh /usr/local/bin/
	sudo install -o root -g root -m 700 server/scripts/mykola-backup server/scripts/mykola-diskwatch /usr/local/sbin/
	sudo install -o root -g root -m 644 server/polkit/*.rules /etc/polkit-1/rules.d/
	sudo install -o root -g root -m 644 server/udev/*.rules /etc/udev/rules.d/
	sudo udevadm control --reload
	sudo udevadm trigger --action=change --subsystem-match=scsi_disk
	sudo install -o root -g root -m 644 server/systemd/* /etc/systemd/system/
	sudo systemctl daemon-reload
	sudo systemctl enable --now mykola-hoststats.timer mykola-diskwatch.timer mykola-diskscan.timer
	sudo systemctl restart mykola-upswatch
