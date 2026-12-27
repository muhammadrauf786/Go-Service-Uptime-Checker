# Security Policy

Supported version: v0.1.0, the initial public release.

Known limits: the health handler has no authentication and exposes dependency URLs, empty URL lists report healthy, 401 and 403 count as down, Stop twice panics, zero interval panics, and zero timeout disables the client timeout. Do not expose the handler publicly without your own access control. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction.
