FROM kalilinux/kali-rolling

ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl git jq \
      nmap nikto sqlmap ffuf nuclei whatweb seclists \
      gobuster feroxbuster httpx-toolkit subfinder dalfox testssl.sh hydra \
    && rm -rf /var/lib/apt/lists/* \
    && nuclei -update-templates -silent

WORKDIR /work

CMD ["bash"]
