# Sessões: risco residual (após 8922b73 / merge e0a924a)

Ler Session não cria sessão; tabela cheia evicta (vencidas → mais antiga sem dados → mais antiga).
Resta: uma página com formulário (Session.token) ou que grava Session sem login ainda pode encher a tabela
e, no pior caso (todas com dados), expulsar sessões reais. Próximo passo: limite de criação por IP
(com -trusted-proxy) e/ou separar a tabela das sessões anônimas (só token) da de sessões com dados.
