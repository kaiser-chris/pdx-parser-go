FUZZTIME ?= 60s

.PHONY: test gametest fuzz vet fmt cover

## test: run every test that needs no game installation
test:
	go test ./...

## gametest: also run the tests against every game installation that is set,
## each by a variable of its own, for example
##   make gametest PDX_VIC3_DIR="C:/Steam/steamapps/common/Victoria 3/game" \
##     PDX_EU5_DIR="C:/Steam/steamapps/common/Europa Universalis V/game" \
##     PDX_CK3_DIR="C:/Steam/steamapps/common/Crusader Kings III/game"
## A game that is not set is not tested. PDX_VIC3_MOD_DIRS, PDX_EU5_MOD_DIRS
## and PDX_CK3_MOD_DIRS optionally add mods on top of their game, in load
## order, separated by ; on Windows and : elsewhere.
export PDX_VIC3_DIR PDX_EU5_DIR PDX_CK3_DIR PDX_VIC3_MOD_DIRS PDX_EU5_MOD_DIRS PDX_CK3_MOD_DIRS

gametest:
	go test -count=1 -v ./...

## fuzz: fuzz every parser for FUZZTIME each
fuzz:
	go test ./script -run '^$$' -fuzz FuzzParse -fuzztime $(FUZZTIME)
	go test ./script -run '^$$' -fuzz FuzzPutDefinition -fuzztime $(FUZZTIME)
	go test ./localization -run '^$$' -fuzz FuzzParse -fuzztime $(FUZZTIME)
	go test ./victoria3 -run '^$$' -fuzz FuzzDecode -fuzztime $(FUZZTIME)
	go test ./asset -run '^$$' -fuzz FuzzRead -fuzztime $(FUZZTIME)
	go test ./genes -run '^$$' -fuzz '^FuzzRead$$' -fuzztime $(FUZZTIME)
	go test ./genes -run '^$$' -fuzz '^FuzzReadString$$' -fuzztime $(FUZZTIME)
	go test ./portrait -run '^$$' -fuzz FuzzRead -fuzztime $(FUZZTIME)

## cover: show test coverage by package
cover:
	go test -cover ./...

vet:
	go vet ./...

fmt:
	go fmt ./...
