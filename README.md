# go-app-template

Starting point of a homelab web app in Go: `/healthz`, an About page in dark mode with the deployed version, a
non-root distroless image, CI, and a release that publishes the image and deploys it.

## New app

1. Create the repository from this template and replace `go-app-template` in `go.mod`, the imports and the pages.
2. In the homelab repository, add `k8s/<repo name>/` (library chart `k8s/charts/app`, see its README) and
   `k8s/apps/<repo name>.yaml`.
3. Add the `HOMELAB_DEPLOY_TOKEN` secret to the repository (fine-grained token limited to the homelab
   repository: contents and pull requests).
4. `just release 0.1.0`.

`just run`, `just test` and `just image` work locally.
