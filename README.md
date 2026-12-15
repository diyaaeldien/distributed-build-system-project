
## Usage

### 1. Start the Coordinator

```bash
./dsbuild coordinator start --port <COORDINATOR_PORT>
```

### 2. Start a Worker

```bash
./dsbuild worker start --coordinator <COORDINATOR_ADDRESS> --port <WORKER_PORT>
```

### 3. Submit a Build

```bash
./dsbuild build submit --path <PROJECT_PATH> --output <OUTPUT_DIRECTORY>
```
