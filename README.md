# NAS Web Manager

Synology NAS를 위한 웹 기반 파일 관리 시스템입니다. Docker Compose를 사용하여 2-tier 아키텍처로 구성됩니다.

## 🏗️ 아키텍처

- **Backend**: Go (Gin Framework)
  - RESTful API 제공
  - 파일 시스템 작업 (CRUD)
  - 썸네일 생성 (이미지/비디오)
  - 시스템 리소스 모니터링
  - Docker 컨테이너 모니터링 및 제어
  
- **Frontend**: React
  - 사용자 친화적 UI
  - 드래그 앤 드롭 업로드
  - 썸네일 미리보기
  - 그리드/리스트 뷰
  - 실시간 시스템 모니터링
  - Docker 컨테이너 관리 대시보드

## 📋 요구사항

- Docker
- Docker Compose
- Synology NAS (또는 Linux 시스템)

## 🚀 설치 및 실행

### Synology NAS 빠른 시작 (권장)

**자동 설치 스크립트 사용:**
```bash
# SSH로 NAS 접속
ssh admin@YOUR_NAS_IP

# 관리자 권한
sudo -i

# 프로젝트 디렉토리로 이동
cd /volume1/docker/nas-web-manager

# 설치 스크립트 실행
bash install-synology.sh
```

스크립트가 자동으로:
- 환경 확인
- NAS IP 설정
- 포트 충돌 확인
- Docker Compose 설정 생성
- 빌드 및 실행

**수동 설치:**
1. `docker-compose.synology.yml`을 `docker-compose.yml`로 복사
2. 파일 내의 `YOUR_NAS_IP`를 실제 NAS IP로 변경
3. `docker-compose up -d --build` 실행

---

### 일반 환경 (Linux/VM)

### 1. 프로젝트 클론 또는 다운로드

```bash
git clone <repository-url>
cd nas-web-manager
```

### 2. Docker Compose 설정 수정

`docker-compose.yml` 파일에서 NAS 볼륨 경로를 실제 환경에 맞게 수정:

```yaml
volumes:
  - /volume1:/nas-data:rw  # 실제 NAS 경로로 변경
  - /var/run/docker.sock:/var/run/docker.sock:ro  # Docker 모니터링을 위한 소켓 (자동 포함됨)
```

**참고**: Docker 소켓 마운트는 컨테이너 모니터링 기능에 필요하며, 읽기 전용(ro)으로 마운트되어 안전합니다.

### 3. 빌드 및 실행

```bash
# 빌드 및 실행
docker-compose up -d --build

# 로그 확인
docker-compose logs -f

# 중지
docker-compose down
```

### 4. 접속

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080

## 🎯 주요 기능

### 파일 관리
- ✅ 파일/폴더 탐색
- ✅ 파일 업로드 (단일/다중, 드래그 앤 드롭)
- ✅ 파일 다운로드
- ✅ 파일/폴더 삭제
- ✅ 파일/폴더 이름 변경
- ✅ 새 폴더 생성
- ✅ 파일 이동 (예정)
- ✅ 파일 복사 (예정)

### UI 기능
- ✅ 그리드 뷰 / 리스트 뷰
- ✅ 이미지/비디오 썸네일 미리보기
- ✅ 파일 타입별 아이콘
- ✅ 다중 파일 선택
- ✅ 우클릭 컨텍스트 메뉴
- ✅ 경로 네비게이션 (Breadcrumb)

### 시스템 모니터링
- ✅ CPU 사용률
- ✅ 메모리 사용률
- ✅ 디스크 사용률
- ✅ 실시간 업데이트 (5초 간격)

### Docker 컨테이너 관리
- ✅ 실행 중인 모든 컨테이너 목록 조회
- ✅ 컨테이너 상태 모니터링 (실행/중지/재시작 중)
- ✅ 컨테이너 시작/중지/재시작 제어
- ✅ 컨테이너 리소스 사용량 확인 (CPU, 메모리)
- ✅ 컨테이너 로그 조회 및 복사
- ✅ 자동 새로고침 (3초 간격)
- ✅ 포트 매핑 정보 표시

## 📁 프로젝트 구조

```
nas-web-manager/
├── docker-compose.yml
├── backend/
│   ├── Dockerfile
│   ├── main.go           # 메인 서버
│   ├── handlers.go       # 파일 관리 핸들러
│   ├── thumbnail.go      # 썸네일 생성
│   ├── system.go         # 시스템 모니터링
│   ├── docker.go         # Docker 컨테이너 관리
│   ├── go.mod
│   └── go.sum
└── frontend/
    ├── Dockerfile
    ├── nginx.conf
    ├── package.json
    ├── public/
    └── src/
        ├── App.js
        ├── pages/
        │   └── FileManager.js
        ├── components/
        │   ├── SystemMonitor.js
        │   ├── DockerMonitor.js
        │   ├── FileList.js
        │   ├── FileItem.js
        │   ├── FileUpload.js
        │   ├── FileContextMenu.js
        │   └── Breadcrumb.js
        └── utils/
            ├── api.js        # API 통신
            └── helpers.js    # 유틸리티 함수
```

## 🔧 커스터마이징

### 포트 변경

`docker-compose.yml`에서 포트를 수정:

```yaml
services:
  backend:
    ports:
      - "8080:8080"  # 원하는 포트로 변경
  
  frontend:
    ports:
      - "3000:80"    # 원하는 포트로 변경
```

### 업로드 파일 크기 제한

`frontend/nginx.conf`에서 수정:

```nginx
client_max_body_size 10G;  # 원하는 크기로 변경
```

### 시스템 모니터링 업데이트 주기

`frontend/src/components/SystemMonitor.js`에서 수정:

```javascript
const interval = setInterval(loadStats, 5000); // 밀리초 단위
```

## 🔐 보안 고려사항

- 경로 탐색 공격 방지 (Path Traversal Protection)
- CORS 설정
- 파일 업로드 검증 (계획)
- 인증/권한 관리 (계획)

## 🐛 문제 해결

### 썸네일이 표시되지 않음

- ffmpeg 및 ImageMagick이 설치되었는지 확인
- 백엔드 로그 확인: `docker-compose logs backend`

### 파일 업로드 실패

- 디스크 공간 확인
- 파일 권한 확인
- nginx 업로드 크기 제한 확인

### 시스템 통계가 표시되지 않음

- 백엔드가 정상 실행 중인지 확인
- API 연결 확인: `curl http://localhost:8080/api/system/stats`

## 📝 라이선스

MIT License

## 🤝 기여

이슈 및 풀 리퀘스트를 환영합니다!
