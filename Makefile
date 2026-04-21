APP = macstrap

.PHONY: build clean

build:
	GOOS=darwin GOARCH=arm64 go build -o $(APP)-arm64 .
	GOOS=darwin GOARCH=amd64 go build -o $(APP)-amd64 .
	lipo -create -output $(APP) $(APP)-arm64 $(APP)-amd64
	rm $(APP)-arm64 $(APP)-amd64
	@echo "✅ $(APP) 編譯完成（Universal Binary）"

clean:
	rm -f $(APP) $(APP)-arm64 $(APP)-amd64
