BINDIR=bin

all: server client

server:
	go build -o $(BINDIR)/server ./cmd/server

client:
	go build -o $(BINDIR)/client ./cmd/client

clean:
	rm -f $(BINDIR)/*
