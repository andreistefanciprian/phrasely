# Cloudflare Tunnel connector

Creates one small private Compute Engine VM running a pinned `cloudflared`, a
dedicated runtime identity, its narrowly scoped Secret Manager grant, and Cloud
NAT for outbound-only connectivity. The VM has no external address and no
inbound firewall rule.

Apply `google/secrets`, `google/private-networking`, and
`cloudflare/tunnel` first. Retrieve the connector token after the
tunnel exists and expose it only as an ephemeral environment variable. This
root writes it with `secret_data_wo`; Terraform does not store it in the plan
or state.

```sh
export TF_VAR_cloudflare_tunnel_token="$(cloudflared tunnel token TUNNEL_ID)"
make plan TF_TARGET=google/cloudflared-connector
make apply TF_TARGET=google/cloudflared-connector
unset TF_VAR_cloudflare_tunnel_token
```

Use a command that does not print the token, disable shell tracing, and unset
the variable immediately after apply. Increment `tunnel_token_version` when
rotating the credential.

The first deployment intentionally uses one VM. For production availability,
add another connector instance in a different `australia-southeast1` zone with
the same runtime identity and token. Cloudflare treats both connections as
replicas of the same tunnel; no DNS or ingress change is required.
