# Room Registry Web Catalog

Static, responsive, read-only package browser for the Room Registry API.

## Preview locally

Run the registry in another terminal:

```sh
ROOM_REGISTRY_TOKEN="replace-this-token" go run ./cmd/room-registry
```

Serve this directory with any static HTTP server, then open the page and connect to `http://127.0.0.1:8080`.

## Publish with GitHub Pages

The page is static and can be hosted from this repository. Configure GitHub Pages to publish from the `/web` directory using a deployment workflow, or copy this directory into the Pages artifact. It does not require a separate repository.

## API connection

The catalog accepts a registry URL through the connection field, a saved browser preference, or the `?api=https://registry.example` query parameter. The registry allows public GET requests from browser origins. The catalog never asks for or stores a publishing token. Publish packages with the Room CLI instead.

The registry must be deployed with persistent storage and HTTPS before public use. Do not expose the registry publishing token in frontend code.
