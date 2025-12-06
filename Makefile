SHELL=/bin/bash

HOST_PORT=8008

comp=docker compose
go_service=go
host=curl http://localhost:${HOST_PORT}
api=${host}/api

.PHONY: $(shell egrep -oh ^[a-zA-Z0-9][a-zA-Z0-9_-]+: $(MAKEFILE_LIST) | sed 's/://')

up:
	@${comp} up -d --build

logs:
	@${comp} logs -f ${go_service}

into:
	@${comp} exec -it ${go_service} bash

restart:
	@${comp} restart ${go_service}

down:
	@${comp} down -v

clear:
	@${comp} down --rmi all --volumes --remove-orphans

clear-restart:
	@make clear && make up

test-root:
	@${host} -i && echo

test-generate:
	@(${api}/generate -F json=@payload_example.json -F pem=@private_key1.pem 2>/dev/null) && echo

test-generate-token:
	@make test-generate | jq '.token' -r

test-generate-and-validate:
	@${api}/validate -i -X POST -H "Authorization: Bearer $$(make test-generate-token)" && echo
