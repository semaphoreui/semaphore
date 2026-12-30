---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# Editar fonte do NetBox

Uma origem importa os anfitriões e os grupos de um inventário gerido a partir dos dispositivos e das máquinas virtuais do NetBox. O NetBox é lido sempre que se prime Sync, e os anfitriões e os grupos ficam alinhados com ele.

## Nome {#inventorySourceForm-name}

O nome da fonte, mostrado no seu cartão e junto dos hosts que ela traz. O campo é obrigatório.

## Endereço do NetBox {#inventorySourceNetbox-url}

O endereço do NetBox, por exemplo `https://netbox.example.com`. O campo é obrigatório.

## Token {#inventorySourceNetbox-key}

Uma chave do tipo Texto do armazém de chaves. Contém um token de API do NetBox, basta um token só de leitura. O campo é obrigatório.

## O que obter {#inventorySourceNetbox-include}

Que registos ler: dispositivos e máquinas virtuais, só dispositivos ou só máquinas virtuais.

## Filtro {#inventorySourceNetbox-filterAdd}

Condições que escolhem os registos. Uma condição é um parâmetro e um valor, enviados ao NetBox tal como escritos, por exemplo `status` = `active`. Serve qualquer parâmetro que o NetBox conheça, como `has_primary_ip`, `tenant__n` ou `cf_env`. Um parâmetro repetido apanha os registos com qualquer um dos seus valores, parâmetros diferentes restringem a escolha em conjunto. O parâmetro `tag` é uma exceção: quando repetido, o registo tem de ter todas as etiquetas. Um parâmetro que o NetBox não conhece é um erro. Vazio significa todos os registos.

## Agrupar por {#inventorySourceNetbox-groupBy}

As características que criam grupos: `site`, `role`, `platform`, `tenant`, `tag` e as restantes da lista, ou um caminho para um campo, por exemplo `custom_fields.environment`. Um grupo tem o nome da característica e do valor, por exemplo `site_dc1`, `role_router` ou `environment_prod`. Vazio significa anfitriões sem grupos.

## Verificar o certificado {#inventorySourceNetbox-verifyCertificate}

Verifica o certificado do NetBox. Se o Semaphore não confiar no certificado, cole o certificado da respetiva autoridade de certificação no campo abaixo e mantenha a verificação ativa. Sem a verificação, alguém na rede pode fazer-se passar pelo NetBox e obter o token.

## Certificado da AC {#inventorySourceNetbox-caCert}

O certificado raiz da autoridade de certificação que emitiu o certificado do NetBox, em formato PEM. É necessário quando o servidor Semaphore ainda não confia nele. Vazio significa os certificados do sistema.

## Endereço de ligação {#inventorySourceNetbox-address}

Que endereço de um anfitrião passa a `ansible_host`: o principal ou o fora de banda. Um anfitrião sem endereço fora de banda recebe o principal.

## Nome do anfitrião {#inventorySourceNetbox-hostName}

Como se chama um anfitrião. Por predefinição é o nome do registo. Os registos com o mesmo nome são todos ignorados e o nome aparece no cartão da origem. Um espaço, uma vírgula, um parêntese e dois pontos num nome passam a `_`.

## Caminho do campo {#inventorySourceNetbox-hostNameField}

O caminho do campo do registo que contém o nome, por exemplo `custom_fields.fqdn`. Um registo com o campo vazio recebe o nome do registo. O campo é obrigatório.

## Escrever a plataforma em ansible_network_os {#inventorySourceNetbox-networkOs}

Escreve em `ansible_network_os` o nome curto da plataforma do anfitrião. Desativado por predefinição.

## Adicionar o contexto de configuração {#inventorySourceNetbox-configContext}

Adiciona o contexto de configuração do anfitrião na variável `config_context`. Desativado por predefinição.

## Nomes no plural {#inventorySourceNetbox-pluralNames}

Dá nomes no plural a grupos e variáveis: grupos `sites_dc1` e `device_roles_router`, variáveis como listas, `sites: [dc1]`. Desativado por predefinição, então os grupos são `site_dc1` e `role_router`, e as variáveis `site: dc1`.

## Nomes de grupos sem prefixo {#inventorySourceNetbox-rawGroupNames}

Dá ao grupo só o valor como nome: `router` em vez de `role_router`. Grupos de características diferentes com o mesmo nome passam a um só grupo. Desativado por predefinição.

## Variáveis próprias {#inventorySourceNetbox-variableAdd}

Adiciona uma variável com o valor de um campo do registo. Indique o nome, por exemplo `bgp_asn`, e o caminho, por exemplo `custom_fields.asn`. O valor pode ser um texto, um número, uma lista ou um objeto.

## Verificar a ligação {#inventorySourceForm-check}

Lê o NetBox com as definições do ecrã e não guarda nada. Mostra quantos anfitriões e grupos uma sincronização traria, os primeiros nomes e o que aconteceria aos anfitriões que já estão no inventário. Se o NetBox recusar, mostra o motivo.

## Sincronizar segundo um agendamento {#inventorySourceForm-syncEnabled}

A origem é sincronizada sem premir Sync. Desative para pausar o agendamento, o intervalo é mantido.

## Intervalo {#inventorySourceForm-syncInterval}

Minutos entre o fim de uma sincronização e a seguinte, de 1 a 525600. Uma sincronização manual reinicia o intervalo. Uma sincronização falhada é repetida após o intervalo.
