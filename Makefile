
RES := admission-controller

build:
	go build -o $(RES) cmd/main.go
	chown :docker admission-controller

run: build
	./$(RES)