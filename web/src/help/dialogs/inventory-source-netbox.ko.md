---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# NetBox 소스 편집

소스는 NetBox의 장치와 가상 머신에서 관리형 인벤토리의 호스트와 그룹을 가져옵니다. Sync를 누를 때마다 NetBox를 읽고, 호스트와 그룹이 그에 맞춰집니다.

## 이름 {#inventorySourceForm-name}

소스의 이름입니다. 카드와 소스가 가져온 호스트 옆에 표시됩니다. 필수 항목입니다.

## NetBox 주소 {#inventorySourceNetbox-url}

NetBox 주소. 예: `https://netbox.example.com`. 이 필드는 필수입니다.

## 토큰 {#inventorySourceNetbox-key}

키 저장소의 문자열 유형 키. NetBox의 API 토큰이 들어 있으며, 읽기 전용 토큰이면 충분합니다. 이 필드는 필수입니다.

## 가져올 대상 {#inventorySourceNetbox-include}

읽을 레코드: 장치와 가상 머신, 장치만 또는 가상 머신만.

## 필터 {#inventorySourceNetbox-filterAdd}

레코드를 고르는 조건. 조건은 매개변수와 값이며 쓴 그대로 NetBox에 전달됩니다. 예: `status` = `active`. `has_primary_ip`, `tenant__n`, `cf_env`처럼 NetBox가 아는 모든 매개변수를 쓸 수 있습니다. 반복한 매개변수는 그 값 중 하나라도 일치하는 레코드를 가져오고, 서로 다른 매개변수는 함께 선택 범위를 좁힙니다. `tag` 매개변수는 예외입니다. 반복하면 모든 태그를 가진 레코드만 가져옵니다. NetBox가 모르는 매개변수는 오류입니다. 비워 두면 모든 레코드입니다.

## 그룹화 기준 {#inventorySourceNetbox-groupBy}

그룹을 만드는 특성: `site`, `role`, `platform`, `tenant`, `tag` 등 목록의 항목, 또는 필드 경로(예: `custom_fields.environment`). 그룹 이름은 특성과 값으로 정해집니다. 예: `site_dc1`, `role_router`, `environment_prod`. 비워 두면 호스트는 그룹 없이 가져옵니다.

## 인증서 확인 {#inventorySourceNetbox-verifyCertificate}

NetBox의 인증서를 확인합니다. Semaphore가 인증서를 신뢰하지 않으면 해당 인증 기관의 인증서를 아래 필드에 붙여 넣고 확인은 켜 두세요. 확인을 끄면 네트워크의 누군가가 NetBox인 척하여 토큰을 얻을 수 있습니다.

## CA 인증서 {#inventorySourceNetbox-caCert}

NetBox 인증서를 발급한 인증 기관의 루트 인증서를 PEM 형식으로 입력합니다. Semaphore 서버가 아직 신뢰하지 않을 때 필요합니다. 비워 두면 시스템 인증서를 사용합니다.

## 연결 주소 {#inventorySourceNetbox-address}

호스트의 어느 주소가 `ansible_host`가 되는지: 기본 주소 또는 대역 외 주소. 대역 외 주소가 없는 호스트는 기본 주소를 씁니다.

## 호스트 이름 {#inventorySourceNetbox-hostName}

호스트를 부르는 이름. 기본값은 레코드의 이름입니다. 이름이 같은 레코드는 모두 건너뛰며, 그 이름은 소스 카드에 표시됩니다. 이름의 공백, 쉼표, 대괄호, 콜론은 `_`로 바뀝니다.

## 필드 경로 {#inventorySourceNetbox-hostNameField}

이름이 들어 있는 레코드 필드의 경로. 예: `custom_fields.fqdn`. 필드가 비어 있는 레코드는 레코드의 이름을 씁니다. 이 필드는 필수입니다.

## 플랫폼을 ansible_network_os에 기록 {#inventorySourceNetbox-networkOs}

`ansible_network_os`에 호스트 플랫폼의 짧은 이름을 기록합니다. 기본값은 꺼짐입니다.

## 구성 컨텍스트 추가 {#inventorySourceNetbox-configContext}

호스트의 구성 컨텍스트를 변수 `config_context`로 추가합니다. 기본값은 꺼짐입니다.

## 복수형 이름 {#inventorySourceNetbox-pluralNames}

그룹과 변수 이름을 복수형으로 짓습니다. 그룹은 `sites_dc1`, `device_roles_router`, 변수는 목록으로 `sites: [dc1]`. 기본값은 꺼짐이며, 그러면 그룹은 `site_dc1`, `role_router`, 변수는 `site: dc1`입니다.

## 접두사 없는 그룹 이름 {#inventorySourceNetbox-rawGroupNames}

그룹 이름을 값만으로 짓습니다. `role_router` 대신 `router`. 서로 다른 특성의 그룹이 이름이 같으면 하나의 그룹이 됩니다. 기본값은 꺼짐입니다.

## 사용자 정의 변수 {#inventorySourceNetbox-variableAdd}

레코드 필드의 값을 가진 변수를 추가합니다. 이름(예: `bgp_asn`)과 경로(예: `custom_fields.asn`)를 지정하세요. 값은 문자열, 숫자, 목록, 객체일 수 있습니다.

## 연결 확인 {#inventorySourceForm-check}

화면의 설정으로 NetBox를 읽고 아무것도 저장하지 않습니다. 동기화가 가져올 호스트와 그룹의 수, 처음 몇 개의 이름, 이미 인벤토리에 있는 호스트가 어떻게 되는지 보여 줍니다. NetBox가 거부하면 이유를 보여 줍니다.

## 일정에 따라 동기화 {#inventorySourceForm-syncEnabled}

Sync를 누르지 않아도 소스가 동기화됩니다. 끄면 일정이 일시 중지되고 간격은 유지됩니다.

## 간격 {#inventorySourceForm-syncInterval}

동기화가 끝난 뒤 다음 동기화까지의 분 수이며, 1부터 525600까지입니다. 수동 동기화를 하면 간격이 다시 시작됩니다. 실패한 동기화는 간격이 지난 뒤 다시 시도됩니다.
