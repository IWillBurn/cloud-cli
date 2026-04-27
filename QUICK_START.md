# Quick Start

## Service

### Run
```bash
make -f scripts/Makefile docker-quick-start
```

### Stop
```bash
make -f scripts/Makefile docker-stop
```

### Clear
```bash
make -f scripts/Makefile docker-stop
```

## Commands

### Help
```bash
mws help
```

```bash
mws help profile
```

### Create
```bash
mws profile create --name=test --user=example --project=new-project
```

### List
```bash
mws profile list
```

### Get
```bash
mws profile get --name=test
```

### Remove
```bash
mws profile remove --name=test
```