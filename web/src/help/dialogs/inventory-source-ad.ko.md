---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Active Directory 소스 편집

소스는 Active Directory 도메인의 컴퓨터 계정에서 관리형 인벤토리의 호스트와 그룹을 가져옵니다. Sync를 누를 때마다 도메인을 읽고, 호스트와 그룹이 도메인과 같은 상태로 유지됩니다.

## 이름 {#inventorySourceForm-name}

소스의 이름입니다. 카드와 소스가 가져온 호스트 옆에 표시됩니다. 필수 항목입니다.

## 도메인 컨트롤러 {#inventorySourceAd-servers}

도메인 컨트롤러의 전체 DNS 이름입니다. 예: `dc01.corp.example.com`. 이름마다 Enter를 누르세요. 이름은 컨트롤러 인증서에 있는 이름 중 하나여야 하므로 도메인 이름이나 IP 주소는 보통 동작하지 않습니다. 포트를 붙일 수 있습니다: `dc01.corp.example.com:636`. 컨트롤러가 여러 개이면 지정한 순서대로 시도하고, 앞의 것이 응답하지 않으면 다음 것을 사용합니다. 필수 항목입니다.

## 계정 {#inventorySourceAd-key}

키 저장소의 비밀번호로 로그인 유형 키입니다. 컴퓨터 계정을 읽을 수 있는 일반 도메인 계정이 들어 있습니다. 사용자 이름에는 도메인이 포함되어야 합니다: `svc@corp.example.com` 또는 `CORP\svc`. 필수 항목입니다.

## 폴더 {#inventorySourceAd-searchBases}

읽을 조직 구성 단위의 고유 이름입니다. 예: `OU=Servers,DC=corp,DC=example,DC=com`. 하위 폴더의 컴퓨터도 읽습니다. 각 폴더는 그룹이 되고, 하위 폴더는 경로로 이름이 붙은 자식 그룹이 됩니다. 예: `servers_web`. 비워 두면 전체 도메인입니다.

## Windows 서버 연결 {#inventorySourceAd-windowsConnection}

Windows 호스트에 설정할 연결 변수를 고릅니다. WinRM (5985)은 `ansible_connection: winrm`, 포트 5985, NTLM을 설정합니다. SSH는 `ansible_connection: ssh`와 셸 `cmd`를 설정합니다. 설정 안 함은 아무것도 쓰지 않으므로 변수는 그룹이나 호스트에서 직접 설정하세요. Windows가 아닌 호스트에는 설정되지 않습니다. 서버용 사용자 이름과 비밀번호는 인벤토리의 '사용자 자격 증명'에서 가져옵니다.

## 암호화 {#inventorySourceAd-encryption}

LDAPS는 포트 636에 연결합니다. StartTLS는 포트 389에 연결한 뒤 암호화를 켭니다. 포트 636이 닫혀 있으면 StartTLS를 사용하세요. 암호화 없는 연결은 불가능합니다.

## CA 인증서 {#inventorySourceAd-caCert}

도메인 인증 기관의 루트 인증서를 PEM 형식으로 입력합니다. Semaphore 서버가 아직 신뢰하지 않을 때 필요합니다. 비워 두면 시스템 인증서를 사용합니다. 도메인에 가입한 컴퓨터에서는 `certutil -ca.cert root.cer`로 저장할 수 있습니다. 그런 다음 `certutil -encode root.cer root.pem`으로 PEM으로 변환합니다.

## 사용 안 함 컴퓨터 포함 {#inventorySourceAd-includeDisabled}

디렉터리에서 사용 안 함으로 되어 있는 컴퓨터 계정도 가져옵니다. 기본값은 꺼짐입니다.

## 필터 {#inventorySourceAd-filter}

레코드를 고르는 LDAP 필터입니다. 기본값은 `(objectCategory=computer)`입니다. 서버만 가져오려면 `(&(objectCategory=computer)(operatingSystem=*Server*))`를 사용하세요.

## 호스트 이름 특성 {#inventorySourceAd-hostNameAttribute}

호스트 이름을 가져올 디렉터리 필드입니다. 기본값은 `dNSHostName`입니다. 값이 비어 있는 레코드는 건너뜁니다.

## 추가 특성 {#inventorySourceAd-extraAttributes}

호스트 변수에 `ad_<이름>`으로 복사할 디렉터리의 추가 필드입니다. 예를 들어 `description`은 `ad_description`이 됩니다.

## 연결 확인 {#inventorySourceForm-check}

화면의 설정으로 디렉터리를 읽고 아무것도 저장하지 않습니다. 동기화가 가져올 호스트와 그룹 수, 처음 몇 개의 이름, 이미 인벤토리에 있는 호스트가 어떻게 되는지 보여 줍니다. 디렉터리가 거부하면 이유를 보여 줍니다.

## 일정에 따라 동기화 {#inventorySourceForm-syncEnabled}

Sync를 누르지 않아도 소스가 동기화됩니다. 끄면 일정이 일시 중지되고 간격은 유지됩니다.

## 간격 {#inventorySourceForm-syncInterval}

동기화가 끝난 뒤 다음 동기화까지의 분 수이며, 1부터 525600까지입니다. 수동 동기화를 하면 간격이 다시 시작됩니다. 실패한 동기화는 간격이 지난 뒤 다시 시도됩니다. 사용자 이름이나 암호가 거부되면 일정이 멈춥니다. 계정을 고친 뒤 수동으로 동기화를 시작하세요.
