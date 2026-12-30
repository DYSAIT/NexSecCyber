FROM golang:1.27-alpine AS go-tools
RUN GOBIN=/out go install github.com/projectdiscovery/interactsh/cmd/interactsh-client@v1.4.1 \
    && GOBIN=/out go install github.com/lc/gau/v2/cmd/gau@v2.2.4

FROM kalilinux/kali-rolling

ENV DEBIAN_FRONTEND=noninteractive

# SecLists (~559 MB) FIRST: tool changes below reuse this layer.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends seclists

# Tool layer: edit here freely; SecLists layer above stays cached.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl git jq \
      nmap nikto sqlmap ffuf nuclei whatweb \
      gobuster feroxbuster httpx-toolkit subfinder dalfox testssl.sh hydra \
      wafw00f dnsx naabu katana sslyze \
      trivy gitleaks arjun python3-impacket impacket-scripts syft grype \
      python3-venv python3-pip

# Ferramentas Python isoladas em venvs (Kali usa Python 3.14).
RUN python3 -m venv /opt/semgrep \
    && /opt/semgrep/bin/pip install --no-cache-dir --disable-pip-version-check semgrep==1.190.0 \
    && ln -s /opt/semgrep/bin/semgrep /usr/local/bin/semgrep \
    && python3 -m venv /opt/schemathesis \
    && /opt/schemathesis/bin/pip install --no-cache-dir --disable-pip-version-check schemathesis==4.36.5 \
    && ln -s /opt/schemathesis/bin/schemathesis /usr/local/bin/schemathesis

COPY --from=go-tools /out/interactsh-client /usr/local/bin/interactsh-client
COPY --from=go-tools /out/gau /usr/local/bin/gau

# commix do apt (Kali) está quebrado (ImportError entry_point); usar upstream.
RUN git clone --depth 1 https://github.com/commixproject/commix.git /opt/commix \
    && sed -i '1s|.*|#!/usr/bin/env python3|' /opt/commix/commix.py \
    && chmod +x /opt/commix/commix.py \
    && ln -s /opt/commix/commix.py /usr/local/bin/commix

RUN nuclei -update-templates -silent

WORKDIR /work

CMD ["bash"]

# ponytail: large layer first; split further only if builds get slow again.
