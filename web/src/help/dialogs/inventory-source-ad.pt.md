---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Editar fonte do Active Directory

Uma fonte importa os anfitriões e grupos de um inventário gerido a partir das contas de computador de um domínio do Active Directory. O domínio é lido de cada vez que Sync é premido, e os anfitriões e grupos são mantidos em sincronia com ele.

## Nome {#inventorySourceForm-name}

O nome da fonte, mostrado no seu cartão e junto dos hosts que ela traz. O campo é obrigatório.

## Controladores de domínio {#inventorySourceAd-servers}

Os nomes DNS completos dos controladores de domínio, por exemplo `dc01.corp.example.com`. Prima Enter depois de cada nome. O nome tem de ser um dos nomes do certificado do controlador, por isso o nome do domínio ou um endereço IP normalmente não funciona. Pode ser adicionada uma porta: `dc01.corp.example.com:636`. Vários controladores são tentados pela ordem indicada, o seguinte quando o anterior não responde. O campo é obrigatório.

## Conta {#inventorySourceAd-key}

Uma chave do tipo Login com senha do Armazenamento de Chaves. Contém uma conta de domínio comum que pode ler contas de computador. O nome de utilizador tem de incluir o domínio: `svc@corp.example.com` ou `CORP\svc`. O campo é obrigatório.

## Pastas {#inventorySourceAd-searchBases}

Os nomes distintos das unidades organizacionais a ler, por exemplo `OU=Servers,DC=corp,DC=example,DC=com`. Os computadores em pastas interiores também são lidos. Cada pasta passa a ser um grupo, e as pastas interiores passam a grupos filhos, com o nome do caminho, por exemplo `servers_web`. Vazio significa todo o domínio.

## Ligação aos servidores Windows {#inventorySourceAd-windowsConnection}

Que variáveis de ligação os anfitriões Windows recebem. WinRM (5985) define `ansible_connection: winrm`, a porta 5985 e NTLM. SSH define `ansible_connection: ssh` com a shell `cmd`. Não definir não escreve nada, defina as variáveis você mesmo num grupo ou anfitrião. Os anfitriões que não são Windows não recebem nenhuma. O nome de utilizador e a palavra-passe para os servidores vêm de «Credenciais do Usuário» do inventário.

## Encriptação {#inventorySourceAd-encryption}

LDAPS liga-se à porta 636. StartTLS liga-se à porta 389 e depois ativa a encriptação. Use StartTLS quando a porta 636 estiver fechada. Uma ligação sem encriptação não é possível.

## Certificado da AC {#inventorySourceAd-caCert}

O certificado raiz da autoridade de certificação do domínio, em formato PEM. É necessário quando o servidor Semaphore ainda não confia nele. Vazio significa os certificados do sistema. Num computador do domínio, `certutil -ca.cert root.cer` guarda-o. Depois, `certutil -encode root.cer root.pem` converte-o em PEM.

## Incluir computadores desativados {#inventorySourceAd-includeDisabled}

Importa também as contas de computador que estão desativadas no diretório. Desativado por predefinição.

## Filtro {#inventorySourceAd-filter}

Um filtro LDAP que escolhe os registos. O valor predefinido é `(objectCategory=computer)`. Para obter só servidores, use `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Atributo do nome do anfitrião {#inventorySourceAd-hostNameAttribute}

O campo do diretório de onde vem o nome do anfitrião. O valor predefinido é `dNSHostName`. Um registo com valor vazio é ignorado.

## Atributos adicionais {#inventorySourceAd-extraAttributes}

Mais campos do diretório a copiar para variáveis do anfitrião como `ad_<nome>`. Por exemplo, `description` passa a `ad_description`.

## Verificar a ligação {#inventorySourceForm-check}

Lê o diretório com as definições no ecrã e não guarda nada. Mostra quantos hosts e grupos uma sincronização traria, os primeiros nomes e o que aconteceria aos hosts que já estão no inventário. Se o diretório recusar, mostra o motivo.

## Sincronizar segundo um agendamento {#inventorySourceForm-syncEnabled}

A origem é sincronizada sem premir Sync. Desative para pausar o agendamento, o intervalo é mantido.

## Intervalo {#inventorySourceForm-syncInterval}

Minutos entre o fim de uma sincronização e a seguinte, de 1 a 525600. Uma sincronização manual reinicia o intervalo. Uma sincronização falhada é repetida após o intervalo. Depois de um nome de utilizador ou uma palavra-passe recusados, o agendamento para. Corrija a conta e inicie uma sincronização manualmente.
