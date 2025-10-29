bin = "playlist-length"

build:
	go build -o ./bin/$(bin) ./cmd/playlist-length

install: build
	cp ./bin/$(bin) ~/bin
