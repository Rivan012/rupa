-include .env
export

.PHONY: setup doctor devices desktop android install logs clean test

setup:
	go run ./cmd/rupa setup

doctor:
	go run ./cmd/rupa doctor

devices:
	go run ./cmd/rupa devices

desktop:
	go run ./cmd/rupa run desktop

android:
	go run ./cmd/rupa build android

install:
	go run ./cmd/rupa run android

logs:
	go run ./cmd/rupa logs

test:
	go run ./cmd/rupa test

clean:
	go run ./cmd/rupa clean
