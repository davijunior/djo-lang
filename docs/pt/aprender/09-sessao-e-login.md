---
titulo: Sessão e login
trilha: Aprender
capitulo: 9
estado: lançada (v0.12.0)
testado_em: "homologation 4f2ae2c (= djo v0.12.0), 2026-12-07; djo serve em 127.0.0.1 por poucos segundos, 11 verificações ok (docs/_exemplos/sites/testar-site-cap09.sh); Hash rodado em script (78 exemplos ok). NÃO testado: HTTPS e o cookie Secure, expiração de sessão, vários servidores"
---

# Capítulo 9: Sessão e login

O servidor web não lembra de ninguém sozinho: cada página que o navegador pede é uma conversa nova. Para **lembrar quem é a pessoa** entre uma página e outra, a djo tem a **sessão**.

Uma **sessão** é um pequeno espaço de memória do servidor reservado a **um** visitante. O navegador guarda só um **cookie** (um bilhetinho) com o número da sessão, chamado `djo_sid`, e a cada página o apresenta. Os dados em si ficam no servidor, não no navegador.

O site de exemplo está em `docs/_exemplos/sites/cap09/`. Os valores são **falsos**: o usuário é `ana` e a senha é `senha-de-teste`.

## Guardar e ler: Session.set e Session.get

| Chamada | Faz |
|---------|-----|
| `Session.set:"chave":valor` | guarda um valor |
| `Session.get:"chave"` | lê o valor, ou `nil` |
| `Session.del:"chave"` | apaga uma chave |
| `Session.clear:` | apaga todos os dados |
| `Session.renew:` | troca o número da sessão, mantendo os dados |
| `Session.destroy:` | encerra a sessão (sair) |
| `Session.token:` e `Session.verify:valor` | o token do formulário (capítulo 7) |

Só cabem dados simples: texto, números, `Bool`, listas e mapas. Guarde o **id** do usuário e busque o resto no banco.

## A senha nunca é guardada

Nunca guarde a senha como a pessoa a digitou. Guarde uma **impressão** dela, que não dá para desfazer, feita com `Hash.password:`. Para conferir depois, use `Hash.verify:`.

```
var a = Hash.password:"senha-de-teste"
var b = Hash.password:"senha-de-teste"
print a == b
print Hash.verify:"senha-de-teste":a
print Hash.verify:"senha-de-teste":b
print Hash.verify:"outra":a
print len:a
print slice:a:0:14
print Hash.verify:"x":"lixo"
```

Saída:

```
false
true
true
false
80
pbkdf2$600000$
false
```

O que isso mostra (rodado):

- Duas impressões da **mesma** senha são **diferentes** (`a == b` é `false`): cada uma leva um **sal** aleatório, um pedaço extra que impede que duas pessoas com a mesma senha tenham a mesma impressão guardada.
- Mesmo assim, as duas **conferem** com a senha certa, e a errada não.
- O texto guardado tem 80 letras e começa com `pbkdf2$600000$` (o método e o número de repetições, 600 mil, de propósito lento para dificultar tentativas).
- `Hash.verify` com um texto qualquer no lugar da impressão dá `false`, **sem erro**.

Para comparar valores secretos (tokens, assinaturas), use `Hash.equal:a:b`, nunca `==`: ele leva o mesmo tempo qualquer que seja o resultado.

## O login completo

Cadastro de teste (`instalar.djo`, rodado uma vez; apaga os usuários e cria `ana`):

```
Http.setheader:"Content-Type":"text/plain; charset=utf-8"
var db = Db.open:"usuarios.db"
Db.exec:db:"CREATE TABLE IF NOT EXISTS usuarios (id INTEGER PRIMARY KEY, nome TEXT UNIQUE, senha TEXT)"
Db.exec:db:"DELETE FROM usuarios"
Db.exec:db:"INSERT INTO usuarios (nome, senha) VALUES (?, ?)":["ana", Hash.password:"senha-de-teste"]
print "pronto"
```

`login.djo.html`:

```
{% var erro = nil %}
{% if{ cond[Http.method: == "POST"] %}
  {% if{ cond[not (Session.verify:(Http.form:"_token"))] %}
    {% Http.status:403 %}
    {% erro = "token inválido" %}
  {% } else{ %}
    {% var db = Db.open:"usuarios.db" %}
    {% var u = Db.one:db:"SELECT id, nome, senha FROM usuarios WHERE nome = ?":[Http.form:"nome"] %}
    {% if{ cond[u != nil and (Hash.verify:(Http.form:"senha"):u["senha"])] %}
      {% Session.renew: %}
      {% Session.set:"usuario_id":u["id"] %}
      {% Session.set:"usuario_nome":u["nome"] %}
      {% Http.redirect:"/painel" %}
    {% } else{ %}
      {% Http.status:401 %}
      {% erro = "nome ou senha incorretos" %}
    {% } %}
  {% } %}
{% } %}
{% if{ cond[erro != nil] %}<p>{{ erro }}</p>{% } %}
<form method="post">
  <input type="hidden" name="_token" value="{{ Session.token: }}">
  <input name="nome">
  <input name="senha" type="password">
  <button>Entrar</button>
</form>
```

`painel.djo.html` (só entra quem fez login):

```
{% if{ cond[Session.get:"usuario_id" == nil] %}
  {% Http.redirect:"/login" %}
{% } %}
<h1>Olá, {{ Session.get:"usuario_nome" }}</h1>
<form method="post" action="/sair">
  <input type="hidden" name="_token" value="{{ Session.token: }}">
  <button>Sair</button>
</form>
```

`sair.djo`:

```
if
    cond[Http.method: != "POST" or not (Session.verify:(Http.form:"_token"))]
    Http.status:403
    print "token inválido"
else
    Session.destroy:
    Http.redirect:"/login"
```

Os pontos importantes:

1. A página confere o **token** do formulário (capítulo 7) antes de qualquer coisa.
2. Procura o usuário pelo **nome** (com `?`, capítulo 8) e confere a senha com `Hash.verify`. Para **nome inexistente** e **senha errada** a resposta é a **mesma** (`401`, "nome ou senha incorretos"): assim ninguém descobre quais nomes existem.
3. No login certo, **`Session.renew:`** troca o número da sessão **antes** de guardar o usuário. Isso impede que alguém que tenha conseguido o número da sessão antiga entre como o usuário.
4. `Http.redirect:"/painel"` manda o navegador para a outra página e **encerra** a página atual.
5. O `painel` manda de volta ao `/login` quem não tem `usuario_id`. Depois de **`Session.destroy:`** (sair), voltar ao painel redireciona ao login.

Resultado do teste (rodado contra um servidor local, sempre com o cookie guardado entre as chamadas):

| Passo | Resposta |
|-------|----------|
| `/painel` sem login | `302` para `/login` |
| login **sem token** | `403` |
| login com senha errada | `401` |
| login com nome inexistente | `401` |
| login certo | `302` para `/painel` |
| número do cookie depois do login | **diferente** do de antes (o `renew` funcionou) |
| `/painel` logado | `<h1>Olá, ana</h1>` |
| `sair` sem token | `403` |
| `sair` com token | `302` para `/login` |
| `/painel` depois de sair | `302` para `/login` |

## Cuidados

- O cookie `djo_sid` é `HttpOnly` (o JavaScript da página não o lê) e `SameSite=Lax`; em HTTPS ganha também `Secure`. (O `Secure` não foi testado: o teste foi em HTTP.)
- As sessões ficam **na memória** do servidor: se você reiniciar o `djo serve`, **todo mundo é deslogado**. Elas expiram depois de 24 horas sem uso (segundo a documentação; não testado).
- Ler a sessão de quem não tem uma **não cria** sessão; só `Session.set`, `Session.renew:` e `Session.token:` criam.
- Um programa que mostra a senha, mesmo em teste, é um programa que a vaza: nunca ponha uma senha real em um exemplo, em um log ou no código.

## Resumo

| Quero… | Escrevo |
|--------|---------|
| guardar a senha | `Hash.password:senha` |
| conferir a senha | `Hash.verify:senha:guardado` |
| lembrar o usuário | `Session.renew:` e depois `Session.set:"usuario_id":id` |
| exigir login | `if cond[Session.get:"usuario_id" == nil]` e `Http.redirect:"/login"` |
| sair | `Session.destroy:` |

## Exercícios

1. Crie uma página `/perfil` que só mostre o nome do usuário logado.
2. Faça o login recusar um nome vazio, com `400` e uma mensagem.
3. Guarde também o papel do usuário (`"admin"` ou `"comum"`) na sessão e mostre uma página só para admin.

## Próximo capítulo

Testar o seu site com `djo spec`.
