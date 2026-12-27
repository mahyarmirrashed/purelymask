<p align="center">
  <img src="extension/public/icon.svg" alt="Purelymask logo" width="128" />
</p>

# Purely Mask

Throwaway email addresses on your own domains, made with the
[Purelymail](https://purelymail.com) API. Inspired by
[Firefox Relay](https://relay.firefox.com).

## Configuration

`purelymaskd` reads these environment variables (see `.env.example`).

| Variable                      | Meaning                                                        |
| ----------------------------- | -------------------------------------------------------------- |
| `PURELYMASK_LISTEN_ADDRESS`   | Where it listens. Default `:8080`.                             |
| `PURELYMASK_DATABASE_PATH`    | The SQLite file. Required, with no default.                    |
| `PURELYMASK_PURELYMAIL_TOKEN` | Purelymail API key. Required.                                  |
| `PURELYMASK_OIDC_ISSUER`      | Issuer URL of the OIDC provider. Required.                     |
| `PURELYMASK_OIDC_AUDIENCE`    | Resource URI of purelymask at the provider. Required.          |
| `PURELYMASK_OIDC_CLIENT_ID`   | Client id of the public client the CLI logs in with. Required. |

## Kubernetes

`k8s/purelymask/` has the manifests. Set your issuer URL and client id in
`configmap.yaml`, your hostname in `ingress.yaml`, and your Purelymail token in
`sealedsecret.yaml` (`secret.yaml` is only a placeholder that shows its shape,
and git ignores `sealedsecret.yaml`).

### Issuer

At your OIDC provider, register an API whose resource URI is
`PURELYMASK_OIDC_AUDIENCE`. Make a public client with the callbacks
`http://127.0.0.1:*/callback` (the CLI) and
`https://<your hostname>/dashboard/callback` (the dashboard), and give it access
to that API. Its client id is `PURELYMASK_OIDC_CLIENT_ID`.

## Dashboard

`purelymaskd` hosts a dashboard at `/dashboard` on its own address, like
`https://purelymask.example.com/dashboard`.

## Command line

Download `purelymask` from the
[releases](https://github.com/mahyarmirrashed/purelymask/releases), then:

```sh
purelymask login --server https://purelymask.example.com
purelymask new --site github.com
```

## Browser extension

`extension/` is a Firefox add-on. On any site it creates an alias named after
the site, fills it into the field you have focused, and lists the aliases you
already have there. The toolbar button shows how many are enabled.

## Local stack

`compose.yaml` runs Pocket ID and `purelymaskd` on your machine, with the
dashboard at `http://localhost:8080/dashboard/`.

1. Copy `.env.example` to `.env` and fill it in.
2. `podman-compose up pocket-id`, and set up Pocket ID at
   `http://localhost:1411`.
3. In Pocket ID, add the API and the client as in Issuer, and put the client's
   id in `.env`.
4. `podman-compose up --build`.
