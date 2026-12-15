FROM ghcr.io/xiaoguang126/agentdeck:latest AS agentdeck

FROM node:24-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates git wget && \
    rm -rf /var/lib/apt/lists/*

RUN npm install -g @google/gemini-cli@latest && npm cache clean --force

# node:24-slim ships a "node" user at UID 1000.
RUN userdel -r node 2>/dev/null; \
    useradd --create-home --shell /bin/bash --uid 1000 agentdeck

COPY --from=agentdeck /usr/bin/agentdeck /usr/bin/agentdeck

USER agentdeck
WORKDIR /home/agentdeck

# Resuming a session fails unless the settings record an auth type;
# GEMINI_API_KEY alone records none.
RUN mkdir .gemini && \
    echo '{"security":{"auth":{"selectedType":"gemini-api-key"}}}' > .gemini/settings.json

# Wins over workspace.root, so workspaces land on the mounted volume.
ENV AGENTDECK_WORKSPACE_ROOT=/home/agentdeck/workspaces

EXPOSE 7678

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO /dev/null http://localhost:7678/readyz || exit 1

# --port wins over server.port, so the server listens where the health check probes.
ENTRYPOINT ["/usr/bin/agentdeck", "--host", "0.0.0.0", "--port", "7678", "--log-format", "json"]
