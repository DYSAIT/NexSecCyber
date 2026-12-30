# Uso

```bash
# inicia ZAP e abre o shell no container (lê TARGET do .env)
# cria a pasta de evidências em workers/<host-do-alvo> e exporta EVIDENCE_DIR
./start.sh

# shell interativo avulso
docker compose run --rm tools

# alvo rodando na sua máquina: use host.docker.internal
ffuf -w /usr/share/seclists/Discovery/Web-Content/common.txt -u http://host.docker.internal:3000/FUZZ -fc 404
nikto -h http://host.docker.internal:3000
nuclei -u http://host.docker.internal:3000 -severity low,medium,high,critical
sqlmap -u "http://host.docker.internal:3000/item?id=1" --batch --dbs

# usando ZAP como proxy (de dentro do container tools)
curl -x http://zap:8080 http://host.docker.internal:3000
```

Browser na máquina host: proxy HTTP `127.0.0.1:8080`. API: `http://127.0.0.1:8080/JSON/core/view/version/`. Para o ZAP alcançar alvo no host, acesse `http://host.docker.internal:<porta>` no browser (o serviço `zap` já tem `host-gateway`).
