# 🔗 URL Shortener

Um encurtador de URL simples desenvolvido com **Go**, **Gin**, **GORM** e **MySQL**.  
Permite gerar URLs curtas e redirecionar para as URLs originais.

## ✨ Funcionalidades

- Criar URLs curtas com base em URLs longas
- Redirecionamento automático ao acessar a URL curta
- Armazenamento persistente usando banco de dados MySQL

## 🧰 Tecnologias utilizadas

- [Go](https://golang.org/) — Linguagem de programação
- [Gin](https://github.com/gin-gonic/gin) — Web framework
- [GORM](https://gorm.io/) — ORM para Go
- [MySQL](https://www.mysql.com/) — Banco de dados relacional

## 📌 Exemplos de uso

1. Criar URL curta - **POST** `/shorten`

```json
{
  "url": "https://www.exemplo.com/url-longa"
}
```

2. Acessar URL original - **GET** `/:short`