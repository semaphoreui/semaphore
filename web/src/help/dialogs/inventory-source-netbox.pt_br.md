---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Editar fonte do NetBox

Uma origem importa os hosts e os grupos de um inventário gerenciado a partir dos dispositivos e das máquinas virtuais do NetBox. O NetBox é lido sempre que Sync é pressionado, e os hosts e os grupos ficam alinhados com ele.

## Nome {#inventorySourceForm-name}

O nome da fonte, mostrado no cartão dela e ao lado dos hosts que ela traz. O campo é obrigatório.

## Endereço do NetBox {#inventorySourceNetbox-url}

O endereço do NetBox, por exemplo `https://netbox.example.com`. O campo é obrigatório.

## Token {#inventorySourceNetbox-key}

Uma chave do tipo Texto do armazém de chaves. Contém um token de API do NetBox, basta um token somente leitura. O campo é obrigatório.

## O que buscar {#inventorySourceNetbox-include}

Quais registros ler: dispositivos e máquinas virtuais, somente dispositivos ou somente máquinas virtuais.

## Filtro {#inventorySourceNetbox-filterAdd}

Condições que escolhem os registros. Uma condição é um parâmetro e um valor, enviados ao NetBox tal como escritos, por exemplo `status` = `active`. Serve qualquer parâmetro que o NetBox conheça, como `has_primary_ip`, `tenant__n` ou `cf_env`. Um parâmetro repetido pega os registros com qualquer um dos seus valores, parâmetros diferentes restringem a escolha em conjunto. O parâmetro `tag` é uma exceção: quando repetido, o registro precisa ter todas as tags. Um parâmetro que o NetBox não conhece é um erro. Vazio significa todos os registros.

## Agrupar por {#inventorySourceNetbox-groupBy}

As características que criam grupos: `site`, `role`, `platform`, `tenant`, `tag` e as restantes da lista, ou um caminho para um campo, por exemplo `custom_fields.environment`. Um grupo tem o nome da característica e do valor, por exemplo `site_dc1`, `role_router` ou `environment_prod`. Vazio significa hosts sem grupos.

## Verificar o certificado {#inventorySourceNetbox-verifyCertificate}

Verifica o certificado do NetBox. Se o Semaphore não confiar no certificado, cole o certificado da autoridade certificadora dele no campo abaixo e mantenha a verificação ativada. Sem a verificação, alguém na rede pode se passar pelo NetBox e obter o token.

## Certificado da AC {#inventorySourceNetbox-caCert}

O certificado raiz da autoridade certificadora que emitiu o certificado do NetBox, em formato PEM. É necessário quando o servidor Semaphore ainda não confia nele. Vazio significa os certificados do sistema.

## Endereço de conexão {#inventorySourceNetbox-address}

Qual endereço de um host vira `ansible_host`: o principal ou o fora de banda. Um host sem endereço fora de banda recebe o principal.

## Nome do host {#inventorySourceNetbox-hostName}

Como um host é chamado. Por padrão é o nome do registro. Os registros com o mesmo nome são todos ignorados e o nome aparece no cartão da origem. Um espaço, uma vírgula, um colchete e dois-pontos em um nome viram `_`.

## Caminho do campo {#inventorySourceNetbox-hostNameField}

O caminho do campo do registro que contém o nome, por exemplo `custom_fields.fqdn`. Um registro com o campo vazio recebe o nome do registro. O campo é obrigatório.

## Gravar a plataforma em ansible_network_os {#inventorySourceNetbox-networkOs}

Grava em `ansible_network_os` o nome curto da plataforma do host. Desativado por padrão.

## Adicionar o contexto de configuração {#inventorySourceNetbox-configContext}

Adiciona o contexto de configuração do host na variável `config_context`. Desativado por padrão.

## Nomes no plural {#inventorySourceNetbox-pluralNames}

Dá nomes no plural a grupos e variáveis: grupos `sites_dc1` e `device_roles_router`, variáveis como listas, `sites: [dc1]`. Desativado por padrão, então os grupos são `site_dc1` e `role_router`, e as variáveis `site: dc1`.

## Nomes de grupos sem prefixo {#inventorySourceNetbox-rawGroupNames}

Dá ao grupo só o valor como nome: `router` em vez de `role_router`. Grupos de características diferentes com o mesmo nome viram um só grupo. Desativado por padrão.

## Variáveis próprias {#inventorySourceNetbox-variableAdd}

Adiciona uma variável com o valor de um campo do registro. Informe o nome, por exemplo `bgp_asn`, e o caminho, por exemplo `custom_fields.asn`. O valor pode ser um texto, um número, uma lista ou um objeto.

## Verificar a conexão {#inventorySourceForm-check}

Lê o NetBox com as configurações da tela e não salva nada. Mostra quantos hosts e grupos uma sincronização traria, os primeiros nomes e o que aconteceria com os hosts que já estão no inventário. Se o NetBox recusar, mostra o motivo.

## Sincronizar conforme um agendamento {#inventorySourceForm-syncEnabled}

A origem é sincronizada sem pressionar Sync. Desative para pausar o agendamento, o intervalo é mantido.

## Intervalo {#inventorySourceForm-syncInterval}

Minutos entre o fim de uma sincronização e a seguinte, de 1 a 525600. Uma sincronização manual reinicia o intervalo. Uma sincronização com falha é repetida após o intervalo.
