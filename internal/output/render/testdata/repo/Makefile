.PHONY: dist upload

dist:
	go build -o dist/app .

upload: dist
	gsutil cp dist/app gs://example-bucket/
