# go-app-template

Starting point of a homelab web app in Go: `/healthz`, an About page in dark mode with the deployed version, a
non-root distroless image, CI, and a release that publishes the image and deploys it.

Derived from [template-repository](https://github.com/frankjuniorr/template-repository).

## New app

The `create-app` Kestra flow of the homelab does these steps. By hand:

1. Create the repository from this template and replace `go-app-template` in `go.mod`, the imports and the pages.
2. `just release 0.1.0` publishes the first image; the deploy job is skipped.
3. In the homelab repository, add `k8s/<repo name>/` (library chart `k8s/charts/app`, see its README) and
   `k8s/apps/<repo name>.yaml`.
4. Once the app exists in the cluster, add the `HOMELAB_DEPLOY_TOKEN` secret (fine-grained token limited to the
   homelab repository: contents and pull requests) and set the repository variable `HOMELAB_DEPLOY` to `true`.
   Later releases then deploy by themselves.

`just run`, `just test` and `just image` work locally.
