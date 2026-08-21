# Como contribuir

## Ambiente

```bash
cd math_arena
go mod download
go run main.go     # http://localhost:8080
```

Não há build step no frontend: edite os arquivos em `math_arena/static/` e recarregue a página (use *hard reload* para evitar cache dos módulos).

O protótipo `0.go` na raiz é legado — novas mudanças vão em `math_arena/`.

## Padrões

**Go**
- Formate com `gofmt -w .` antes de commitar; `go vet ./...` deve passar.
- Todo acesso ao mapa `rooms` precisa estar protegido pelo `mutex`.

**JavaScript**
- ES Modules com `import`/`export` nomeados; nada de variáveis globais em `window`.
- Mantenha as responsabilidades separadas: rede em `network.js`, regras em `game.js`, telas e estado em `orchestrator.js`. Se um módulo precisa avisar outro, exporte uma função em vez de manipular o DOM alheio.
- Acesso ao DOM sempre pelos ids listados em [docs/modulos-frontend.md](docs/modulos-frontend.md).

**Documentação**
- Mudou o protocolo (novo `type` de mensagem ou campo do estado)? Atualize [docs/protocolo.md](docs/protocolo.md).
- Criou/renomeou export de módulo? Atualize [docs/modulos-frontend.md](docs/modulos-frontend.md).
- Resolveu um item de [docs/limitacoes.md](docs/limitacoes.md)? Remova a entrada no mesmo PR.

## Teste manual mínimo

1. Duas abas em `localhost:8080`, mesmo código de sala; uma cria, a outra entra.
2. As duas devem chegar à arena com a rodada 1 visível.
3. Responder corretamente avança a rodada e soma ponto **nas duas telas** (o placar do oponente precisa mudar).
4. Responder errado mostra o feedback vermelho e mantém a rodada.
5. Passar da rodada 8 leva à tela final, com vencedor coerente nos dois lados.
6. Entrar num código inexistente mostra "Sala cheia ou inexistente!".

## Checklist de PR

- [ ] `gofmt` e `go vet` limpos
- [ ] Sem erros no console do navegador durante o fluxo acima
- [ ] Documentação afetada atualizada
- [ ] Binários (`*.exe`) fora do commit
