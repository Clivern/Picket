PYTHON ?= python


help: Makefile
	@echo
	@echo " Choose a command run in Riot:"
	@echo
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'
	@echo


## config: Install dependencies.
config:
	$(PYTHON) -m pip install ansible
	$(PYTHON) -m pip install ansible-lint


## lint: Lint ansible files.
lint:
	ansible-lint -v

## ship: Ship Application Code.
ship:
	@echo "\n>> ============= Ship Application Code ============= <<"
	cd ship;ansible-playbook app_playbook.yml


.PHONY: help ship lint config