# mcp-fiddle

## MCP Server
```
go run main.go server
```

will run on a local mcp server on localhost:51800, which verifies DCR tokens at the given issuer.

Put the following in server.yaml
```yaml
public_url : http://localhost:51800
listen_address : "localhost:51800"
issuer : <your-issuer>
```

## Pomerium setup (DCR only for localhost)


Partial pomerium config:
```yaml
runtime_flags:
  mcp: true
  mcp_dynamic_client_registration: true
  debug_admin_endpoints: true

# if MCP Client using DCR
mcp_allowed_as_metadata_domains:
  - <auth0 tenant>

mcp_allowed_client_id_domains:
  - chatgpt.com
  - claude.ai
  - "*.localhost.pomerium.io"

idp_provider: auth0
# ...

routes:
  # ...
  - from : https://pomerium-local-mcp.localhost.pomerium.io
    to : http://localhost:51800/mcp
    allow_any_authenticated_user : true
    name : local MCP
    mcp: 
      server : {}
```


Add to Claude:
```
claude mcp add local --transport http https://pomerium-local-mcp.localhost.pomerium.io
```

Add to Codex:
```
claude mcp add local --url https://pomerium-local-mcp.localhost.pomerium.io
```