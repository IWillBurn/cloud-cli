# mws - Cloud CLI

**[README in Russian](./README_RU.md)**

This repository provides a template for a cloud CLI that already implements profile management functionality. The CLI supports creating, viewing, listing, and deleting profiles stored in YAML files.

The project uses [Cobra](https://github.com/spf13/cobra), the standard framework for building CLI applications in Go.

The architecture is based on the [Helm CLI](https://github.com/helm/helm).

A two-stage containerization approach based on alpine is implemented, where the built binary is added to `/usr/local/bin/` inside the image.

For easier testing, the Go [Makefile](./scripts/Makefile) template has been extended. Recommended commands for a quick start are available in [QUICK_START](./QUICK_START.md).