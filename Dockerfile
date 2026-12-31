FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS go-tools
RUN GOBIN=/out go install github.com/projectdiscovery/interactsh/cmd/interactsh-client@v1.4.1 \
    && GOBIN=/out go install github.com/lc/gau/v2/cmd/gau@v2.2.4

FROM kalilinux/kali-rolling@sha256:571bb05a73488fab96f19728a1d3e9e53a9e64288efcc4bd19bd0a30bdf94373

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

# Obscura Browser (browser headless para agentes/scraping) — build stealth fixado por versão e SHA-256.
ARG TARGETARCH
ARG OBSCURA_VERSION=0.3.0
RUN set -eux; \
    case "${TARGETARCH:-amd64}" in \
      amd64) asset="obscura-x86_64-linux-stealth.tar.gz"; sha256="193a552e1a50cdc440bd126d6c1aaa71126b11cb4395bd3b579daa81b320f2a0" ;; \
      arm64) asset="obscura-aarch64-linux-stealth.tar.gz"; sha256="7822fc44dbc4767d84eafbf1055cafa6f5d69c5a218177c978581211339ad122" ;; \
      *) echo "Arquitetura não suportada pelo Obscura: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    curl -fsSLo /tmp/obscura.tar.gz "https://github.com/h4ckf0r0day/obscura/releases/download/v${OBSCURA_VERSION}/${asset}"; \
    echo "${sha256}  /tmp/obscura.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/obscura.tar.gz -C /usr/local/bin obscura obscura-worker; \
    chmod +x /usr/local/bin/obscura /usr/local/bin/obscura-worker; \
    rm /tmp/obscura.tar.gz; \
    obscura --version

# commix do apt (Kali) está quebrado (ImportError entry_point); usar upstream.
RUN git init /opt/commix \
    && git -C /opt/commix fetch --depth 1 https://github.com/commixproject/commix.git e2530c4385fac2a4ca89abea7859a89a58789053 \
    && git -C /opt/commix checkout FETCH_HEAD \
    && sed -i '1s|.*|#!/usr/bin/env python3|' /opt/commix/commix.py \
    && chmod +x /opt/commix/commix.py \
    && ln -s /opt/commix/commix.py /usr/local/bin/commix

# templates fixados por tag (evita resultados divergentes entre builds)
RUN git init /root/nuclei-templates \
    && git -C /root/nuclei-templates fetch --depth 1 https://github.com/projectdiscovery/nuclei-templates.git v10.5.5 \
    && git -C /root/nuclei-templates checkout FETCH_HEAD \
    && rm -rf /root/nuclei-templates/.git

COPY scripts/tools-entrypoint.sh /usr/local/bin/nexsec-entrypoint
COPY scripts/tools-shell.sh /etc/profile.d/nexsec-target.sh
RUN chmod +x /usr/local/bin/nexsec-entrypoint /etc/profile.d/nexsec-target.sh \
    && printf '\n. /etc/profile.d/nexsec-target.sh\n' >> /etc/bash.bashrc \
    && printf '\n. /etc/profile.d/nexsec-target.sh\n' >> /root/.bashrc

WORKDIR /work

ENTRYPOINT ["/usr/local/bin/nexsec-entrypoint"]
CMD ["bash"]

# ponytail: large layer first; split further only if builds get slow again.
