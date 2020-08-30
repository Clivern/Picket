PYTHON ?= python


help: Makefile
	@echo
	@echo " Choose a command run in Riot:"
	@echo
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'
	@echo


## provision: Provision Infrastructure.
provision:
	@echo "\n>> ============= Provision Infrastructure ============= <<"

## setup: Setup Infrastructure.
setup:
	@echo "\n>> ============= Setup Infrastructure ============= <<"


## ship: Ship Application Code.
ship:
	@echo "\n>> ============= Ship Application Code ============= <<"


.PHONY: help