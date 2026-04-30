# Agent Notes

This repository builds the `riverside` CLI for the Riverside.fm Business API.

- Use `go test ./...` before handing off changes.
- Keep command names in the `riverside <resource> <action>` shape used by the sibling CLIs.
- Use JSON as the default output format. Table and CSV output are implemented for human/scanner workflows.
- Download commands write raw bytes to `--output-file`; do not route binary media through the normal formatter.
