# Deploy

O projeto é um binário Go único que serve tanto o WebSocket de sinalização quanto os arquivos estáticos, então basta hospedar esse binário.

## Porta

`math_arena/main.go` escuta fixo em `:8080`. Plataformas como Render, Railway e Fly.io injetam a porta na variável `PORT`; para rodar nelas, ajuste:

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}
http.ListenAndServe(":"+port, nil)
```

## URL do servidor de sinalização no cliente

`math_arena/static/js/network.js` tem a constante:

```js
const cloudServerUrl = "wss://seu-servidor-de-sinalizacao.onrender.com/ws";
```

Ela é usada sempre que o site **não** está em `localhost`/`127.0.0.1`. Duas opções:

1. **Frontend e servidor no mesmo host** (recomendado): use sempre a origem atual e apague a constante —
   `const wsUrl = wsProtocol + window.location.host + "/ws";`
2. **Frontend separado** (ex. Pages/Netlify): substitua o placeholder pela URL real do servidor. Em páginas HTTPS o esquema precisa ser `wss://`.

## Exemplo: Render.com

1. Suba o projeto num repositório Git.
2. Crie um *Web Service* apontando para o repo, ambiente **Go**.
3. Root Directory: `math_arena` — Build: `go build -o app .` — Start: `./app`.
4. Aplique o ajuste de `PORT` acima, senão o serviço não sobe.
5. Publique e atualize `cloudServerUrl` com `wss://<seu-app>.onrender.com/ws`.

## Docker (alternativa)

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY math_arena/ .
RUN go build -o /app .

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /app /app/app
COPY math_arena/static ./static
EXPOSE 8080
CMD ["/app/app"]
```

`./static` precisa estar no diretório de trabalho, pois o `FileServer` usa caminho relativo.

## Rede e NAT

A conexão P2P usa apenas o STUN público do Google. Em redes corporativas ou NAT simétrico o ICE pode falhar e a partida nunca começa; nesse cenário é necessário um servidor **TURN** (ex. coturn) adicionado em `iceServers`.

## Itens a não versionar

O `.gitignore` da raiz já cobre binários (`*.exe`, `/math_arena/math_arena`) e pacotes (`*.zip`). Os arquivos `math_arena.exe` e `math_arena.zip` commitados antes dele continuam rastreados; para removê-los do repositório mantendo a cópia local:

```bash
git rm --cached math_arena.exe math_arena.zip
```
