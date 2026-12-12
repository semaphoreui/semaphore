---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Editar fonte do Active Directory

Uma fonte importa os hosts e grupos de um inventário gerenciado das contas de computador de um domínio do Active Directory. O domínio é lido a cada vez que Sync é pressionado, e os hosts e grupos são mantidos em sincronia com ele.

## Nome {#inventorySourceForm-name}

O nome da fonte, mostrado no cartão dela e ao lado dos hosts que ela traz. O campo é obrigatório.

## Controladores de domínio {#inventorySourceAd-servers}

Os nomes DNS completos dos controladores de domínio, por exemplo `dc01.corp.example.com`. Pressione Enter após cada nome. O nome deve ser um dos nomes do certificado do controlador, então o nome do domínio ou um endereço IP normalmente não funciona. Uma porta pode ser adicionada: `dc01.corp.example.com:636`. Vários controladores são tentados na ordem informada, o próximo quando o anterior não responde. O campo é obrigatório.

## Conta {#inventorySourceAd-key}

Uma chave do tipo Login com senha do Armazenamento de Chaves. Ela guarda uma conta de domínio comum que pode ler contas de computador. O nome de usuário deve incluir o domínio: `svc@corp.example.com` ou `CORP\svc`. O campo é obrigatório.

## Pastas {#inventorySourceAd-searchBases}

Os nomes distintos das unidades organizacionais a ler, por exemplo `OU=Servers,DC=corp,DC=example,DC=com`. Os computadores em pastas internas também são lidos. Cada pasta vira um grupo, e as pastas internas viram grupos filhos, nomeados pelo caminho, por exemplo `servers_web`. Vazio significa todo o domínio.

## Conexão com servidores Windows {#inventorySourceAd-windowsConnection}

Quais variáveis de conexão os hosts Windows recebem. WinRM (5985) define `ansible_connection: winrm`, a porta 5985 e NTLM. SSH define `ansible_connection: ssh` com o shell `cmd`. Não definir não grava nada, defina as variáveis você mesmo em um grupo ou host. Hosts que não são Windows não recebem nenhuma. O nome de usuário e a senha para os servidores vêm de “Credenciais do Usuário” do inventário.

## Criptografia {#inventorySourceAd-encryption}

LDAPS conecta à porta 636. StartTLS conecta à porta 389 e depois ativa a criptografia. Use StartTLS quando a porta 636 estiver fechada. Uma conexão sem criptografia não é possível.

## Certificado da AC {#inventorySourceAd-caCert}

O certificado raiz da autoridade certificadora do domínio, em formato PEM. É necessário quando o servidor Semaphore ainda não confia nele. Vazio significa os certificados do sistema. Em uma máquina do domínio, `certutil -ca.cert root.cer` o salva. Depois, `certutil -encode root.cer root.pem` o converte em PEM.

## Incluir computadores desativados {#inventorySourceAd-includeDisabled}

Importa também as contas de computador que estão desativadas no diretório. Desativado por padrão.

## Filtro {#inventorySourceAd-filter}

Um filtro LDAP que escolhe os registros. O padrão é `(objectCategory=computer)`. Para pegar só servidores, use `(&(objectCategory=computer)(operatingSystem=*Server*))`.

## Atributo do nome do host {#inventorySourceAd-hostNameAttribute}

O campo do diretório de onde vem o nome do host. O padrão é `dNSHostName`. Um registro com valor vazio é ignorado.

## Atributos adicionais {#inventorySourceAd-extraAttributes}

Mais campos do diretório a copiar para variáveis do host como `ad_<nome>`. Por exemplo, `description` vira `ad_description`.

## Verificar a conexão {#inventorySourceForm-check}

Lê o diretório com as configurações da tela e não salva nada. Mostra quantos hosts e grupos uma sincronização traria, os primeiros nomes e o que aconteceria com os hosts que já estão no inventário. Se o diretório recusar, mostra o motivo.

## Sincronizar conforme um agendamento {#inventorySourceForm-syncEnabled}

A origem é sincronizada sem pressionar Sync. Desative para pausar o agendamento, o intervalo é mantido.

## Intervalo {#inventorySourceForm-syncInterval}

Minutos entre o fim de uma sincronização e a seguinte, de 1 a 525600. Uma sincronização manual reinicia o intervalo. Uma sincronização com falha é repetida após o intervalo. Depois de um nome de usuário ou uma senha recusados, o agendamento para. Corrija a conta e inicie uma sincronização manualmente.
