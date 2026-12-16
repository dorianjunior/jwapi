# JW Study 2026

Leitor independente de publicações do JW.org. O padrão é português do Brasil. Requer Docker com Compose e acesso à internet para o primeiro download de cada publicação.

## Iniciar

```sh
docker compose up -d --build
docker compose ps
```

Abra [http://127.0.0.1:8080](http://127.0.0.1:8080). O texto diário vem da Biblioteca On-line. Ao abrir Publicações pela primeira vez, o aplicativo baixa o catálogo. Quando não há edição EPUB, o leitor abre o PDF oficial dentro da aplicação, com navegação por página e zoom. O arquivo fica no volume local. Alguns itens do catálogo não estão disponíveis em nenhum desses formatos. O texto diário está integrado em português, inglês, espanhol e francês. O leitor salva as publicações abertas para uso posterior.

## Dados e privacidade

O botão **Ler comentário** expande o texto na própria tela. A aba **Reuniões** abre os estudos no leitor local. O servidor ainda consulta a Biblioteca On-line para obter novos textos, comentários, índices e imagens. Se a fonte estiver indisponível, o leitor mantém o conteúdo em cache e oferece a publicação anual do texto diário ou o PDF das reuniões quando disponíveis.

O volume Docker `dados` guarda o banco de anotações, os destaques, as preferências e os downloads. Para parar sem apagar dados, execute `docker compose down`. Evite a opção `-v` se quiser preservar seus dados. O volume é independente da pasta `~/LibJWgo` da instalação nativa. Faça backup antes de atualizar ou migrar dados.

A porta é publicada somente no computador local. O aplicativo é de uso pessoal, sem conta ou senha. Não exponha a porta na rede, não use proxy público e não compartilhe o computador com usuários não confiáveis. Outros processos locais podem acessar o serviço. Consultas de idioma, texto diário, catálogo e publicação são enviadas aos sites do provedor. As anotações ficam no banco local.

## Desenvolvimento

Para compilar sem Docker, use Go 1.27 com CGO e um compilador C. Execute `go test ./...` e `go run -tags sqlite_omit_load_extension .`. Por padrão o servidor usa 127.0.0.1:8080 e a pasta ~/LibJWgo. A variável JW_CONTAINER=1 é reservada ao Compose.

O leitor usa a distribuição local do PDF.js da Mozilla (pdfjs-dist 6.5.438, versão legacy, licença Apache 2.0 em webui/html/static/pdfjs/LICENSE). A interface web usa rotas por fragmento. Para a API local, use o cabeçalho `X-JW-Study: 1` e o host 127.0.0.1:8080. As gravações usam POST e corpo de texto. A versão 2026 aposentou a descoberta de IPs, as rotas antigas de alertas e o acesso por iframe. Os projetos móveis em dist são experimentais e não integram a imagem Docker.

Na tela Reuniões em português do Brasil, o modo de leitura consulta o índice e a programação semanal da Biblioteca On-line para abrir o artigo de A Sentinela ou a seção da apostila. O texto é exibido com os controles de anotações e destaques. A opção Ver PDF abre a edição completa no visualizador integrado.
