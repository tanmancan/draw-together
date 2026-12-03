# draw-together

## Quick-start using the command line tool

### Using the CLI

There is a CLI tool provided that can be used to build and run the application.

View all available options via `./draw-together -h`:

```
$ ./draw-together -h

Command line tool to help build and run the application.

Usage:

    ./draw-together [-bcdeprh]

With no options, builds the production images without running them.

Actions:

    -b  Build the images. Stops running containers first.
    -r  Run the application from previously built images.
        Combine with -b to build, then run.
    -e  Create .env (production) and .env.dev (development)
        if they do not exist.
    -p  Print the Bake config without building. With -r, also
        print the Compose config instead of starting containers.

Modifiers:

    -d  Use development mode with -b, -r or -p.
    -c  Build without cache. Use with -b.

    -h  Show help text.

Examples:

    ./draw-together -br     Build and run in production mode.
    ./draw-together -bdr    Build and run in development mode.
    ./draw-together -bc     Rebuild production images without cache.
```

Generate `.env` file:

```bash
./draw-together -e
```

To enable the "AI Guess Drawing" feature using a local model, see [Image detection with Ollama](#image-detection-with-ollama).

Build the app:

```bash
./draw-together -b
```

Run the app:

```bash
./draw-together -r
```

Application will be available via:

```
https://localhost:8443
```

Local development version uses a self signed certificate, so you may need to accept any browser warnings regarding SSL errors.

## Image detection with Ollama

Detection can use a local model served by [Ollama](https://ollama.com) instead of Azure, so no API key is needed.

Detection currently works in development mode only. The production UI build does not receive the `ENABLE_DETECT` setting, so the "AI Guess Drawing" button does not appear there.

1. Install Ollama from [ollama.com/download](https://ollama.com/download) and make sure it is running.

2. Download a model that accepts images:

    ```bash
    ollama pull gemma3:4b
    ```

3. Create the env files, if you have not already:

    ```bash
    ./draw-together -e
    ```

4. Set the following values in `.env`. If your `.env` predates Ollama support, add any that are missing.

    ```conf
    ENABLE_DETECT=true
    SERVICE_DETECT_REPLICAS=1
    DETECTION_PROVIDER="ollama"
    # Address of Ollama on the host, as seen from inside a container
    OLLAMA_ENDPOINT="http://host.docker.internal:11434"
    OLLAMA_MODEL="gemma3:4b"
    ```

5. Build and run in development mode:

    ```bash
    ./draw-together -bdr
    ```

6. Open `https://localhost:5173`, draw something on a board and click "AI Guess Drawing". The first request can be slow while Ollama loads the model.

### Troubleshooting

View the detection service logs:

```bash
docker compose logs -f detect
```

- **Model not found:** run `ollama pull` with the same name as `OLLAMA_MODEL`.
- **Connection refused:** check that Ollama is running with `curl http://localhost:11434/api/tags`.
- **Linux:** `host.docker.internal` is not defined by default. Add `extra_hosts: ["host.docker.internal:host-gateway"]` to the `detect` service in `docker-compose.yaml`, and start Ollama with `OLLAMA_HOST=0.0.0.0` so containers can reach it. This exposes Ollama on your network, so restrict access with a firewall.
