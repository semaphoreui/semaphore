---
form: src/components/ExecutionEnvironmentForm.vue
---

# 실행 환경

작업에 필요한 도구가 담긴 컨테이너 이미지에 이름을 붙인 것입니다. 템플릿은 환경을 선택하거나 프로젝트의 기본값을 사용합니다. Claude 및 Codex 템플릿은 기본값을 사용하지 않습니다. 작업은 Docker 또는 Kubernetes 실행기를 쓰는 러너에서만 컨테이너로 실행됩니다.

## 이름 {#executionEnvironment-name}

목록에 표시되는 환경 이름으로, 프로젝트에서 고유합니다. 필수 항목입니다.

## 설명 {#executionEnvironment-description}

환경의 용도입니다. 목록에서 이름 아래에 표시됩니다.

## Image {#executionEnvironment-image}

작업 컨테이너를 시작하는 이미지입니다. 예: `quay.io/ansible/awx-ee:24.6.1`. 필수 항목입니다.

태그와 다이제스트가 모두 없으면 `latest`가 되어 작업 사이에 바뀔 수 있으므로 버전을 지정하세요. 변경은 새 작업에만 적용되며, 작업은 생성될 때의 이미지를 유지합니다.

## Pull policy {#executionEnvironment-pullPolicy}

러너가 이미지를 가져오는 시점입니다. **Always**: 작업마다, **If not present**: 러너에 없을 때만, **Never**: 가져오지 않음. **As set on the runner**: 러너 구성을 따릅니다. Docker에서는 해당 구성의 `always` 또는 `never` 값이 이 필드보다 우선합니다.

공유 러너에 이미 있는 비공개 이미지 사본은 여기서 무엇을 선택하든 다른 프로젝트도 사용할 수 있습니다. Docker에서 이를 막으려면 러너 구성에서 정책을 `always` 값으로 설정하세요.

## Registry credential {#executionEnvironment-registryKeyId}

러너가 레지스트리에 로그인할 때 쓰는 이 프로젝트의 로그인 및 비밀번호 키입니다. 공개 이미지라면 비워 두세요.

이미지의 레지스트리가 바뀌면 비밀번호가 다른 호스트로 전송되지 않도록 키가 지워집니다.
