FROM kalilinux/kali-rolling

ENV DEBIAN_FRONTEND=noninteractive

# Tool layer: changes here do not rebuild large SecLists layer below.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl git jq \
      nmap nikto sqlmap ffuf nuclei whatweb \
      gobuster feroxbuster httpx-toolkit subfinder dalfox testssl.sh hydra \
      wafw00f commix dnsx naabu katana sslyze

# SecLists is large (~559 MB); isolate it so tool changes reuse this layer.
RUN --mount=type=cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,target=/var/lib/apt/lists,sharing=locked \
    apt-get update && apt-get install -y --no-install-recommends seclists

RUN nuclei -update-templates -silent

WORKDIR /work

CMD ["bash"]

# ponytail: layers separated + apt cache mounts; split further only if builds get slow again.
