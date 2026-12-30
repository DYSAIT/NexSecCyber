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
      wafw00f dnsx naabu katana sslyze

# commix do apt (Kali) está quebrado (ImportError entry_point); usar upstream.
RUN git clone --depth 1 https://github.com/commixproject/commix.git /opt/commix \
    && sed -i '1s|.*|#!/usr/bin/env python3|' /opt/commix/commix.py \
    && chmod +x /opt/commix/commix.py \
    && ln -s /opt/commix/commix.py /usr/local/bin/commix

RUN nuclei -update-templates -silent

WORKDIR /work

CMD ["bash"]

# ponytail: large layer first; split further only if builds get slow again.
