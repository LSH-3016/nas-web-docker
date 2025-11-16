#!/bin/bash

# Synology NAS 빠른 설치 스크립트
# 사용법: sudo bash install-synology.sh

echo "========================================="
echo "  NAS Web Manager - Synology 설치"
echo "========================================="
echo ""

# 색상 정의
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 1. 환경 확인
echo -e "${YELLOW}[1/6] 환경 확인 중...${NC}"

# Docker 확인
if ! command -v docker &> /dev/null; then
    echo -e "${RED}❌ Docker가 설치되지 않았습니다.${NC}"
    echo "   Synology Package Center에서 Docker를 설치해주세요."
    exit 1
fi

# Docker Compose 확인
if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}❌ Docker Compose가 설치되지 않았습니다.${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Docker 버전: $(docker --version)${NC}"
echo -e "${GREEN}✓ Docker Compose 버전: $(docker-compose --version)${NC}"

# 2. NAS IP 주소 입력받기
echo ""
echo -e "${YELLOW}[2/6] NAS IP 주소 설정${NC}"
read -p "NAS IP 주소를 입력하세요 (예: 192.168.1.100): " NAS_IP

if [ -z "$NAS_IP" ]; then
    echo -e "${RED}❌ IP 주소가 입력되지 않았습니다.${NC}"
    exit 1
fi

echo -e "${GREEN}✓ NAS IP: $NAS_IP${NC}"

# 3. 포트 확인
echo ""
echo -e "${YELLOW}[3/6] 포트 충돌 확인 중...${NC}"

if netstat -tuln 2>/dev/null | grep -q ":8081 "; then
    echo -e "${YELLOW}⚠ 포트 8081이 이미 사용 중입니다.${NC}"
    read -p "다른 포트를 사용하시겠습니까? (기본값: 8082): " BACKEND_PORT
    BACKEND_PORT=${BACKEND_PORT:-8082}
else
    BACKEND_PORT=8081
fi

if netstat -tuln 2>/dev/null | grep -q ":3001 "; then
    echo -e "${YELLOW}⚠ 포트 3001이 이미 사용 중입니다.${NC}"
    read -p "다른 포트를 사용하시겠습니까? (기본값: 3002): " FRONTEND_PORT
    FRONTEND_PORT=${FRONTEND_PORT:-3002}
else
    FRONTEND_PORT=3001
fi

echo -e "${GREEN}✓ Backend 포트: $BACKEND_PORT${NC}"
echo -e "${GREEN}✓ Frontend 포트: $FRONTEND_PORT${NC}"

# 4. docker-compose.yml 생성
echo ""
echo -e "${YELLOW}[4/6] Docker Compose 설정 생성 중...${NC}"

# Synology 호환성을 위한 환경변수 설정
export DOCKER_BUILDKIT=0
export COMPOSE_DOCKER_CLI_BUILD=0

cat > docker-compose.yml << EOF
version: '3.3'

services:
  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: nas-backend
    userns_mode: "host"
    ports:
      - "$BACKEND_PORT:8080"
    volumes:
      - /volume1:/nas-data:rw
      - /var/run/docker.sock:/var/run/docker.sock:ro
    environment:
      - NAS_ROOT=/nas-data
      - PORT=8080
      - DOCKER_HOST=unix:///var/run/docker.sock
      - TZ=Asia/Seoul
    restart: unless-stopped
    networks:
      - nas-network
    user: root
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    container_name: nas-frontend
    userns_mode: "host"
    ports:
      - "$FRONTEND_PORT:80"
    depends_on:
      - backend
    environment:
      - REACT_APP_API_URL=http://$NAS_IP:$BACKEND_PORT
      - TZ=Asia/Seoul
    restart: unless-stopped
    networks:
      - nas-network

networks:
  nas-network:
    driver: bridge
EOF

echo -e "${GREEN}✓ docker-compose.yml 생성 완료${NC}"

# 5. 기존 컨테이너 중지
echo ""
echo -e "${YELLOW}[5/6] 기존 컨테이너 중지 중...${NC}"
docker-compose down 2>/dev/null || true
echo -e "${GREEN}✓ 기존 컨테이너 중지 완료${NC}"

# 6. 빌드 및 실행
echo ""
echo -e "${YELLOW}[6/6] 빌드 및 실행 중... (시간이 걸릴 수 있습니다)${NC}"
docker-compose up -d --build

if [ $? -eq 0 ]; then
    echo ""
    echo -e "${GREEN}=========================================${NC}"
    echo -e "${GREEN}  ✓ 설치 완료!${NC}"
    echo -e "${GREEN}=========================================${NC}"
    echo ""
    echo "접속 정보:"
    echo -e "  Frontend: ${GREEN}http://$NAS_IP:$FRONTEND_PORT${NC}"
    echo -e "  Backend:  ${GREEN}http://$NAS_IP:$BACKEND_PORT${NC}"
    echo ""
    echo "로그 확인:"
    echo "  docker-compose logs -f"
    echo ""
    echo "중지:"
    echo "  docker-compose down"
    echo ""
else
    echo -e "${RED}=========================================${NC}"
    echo -e "${RED}  ❌ 설치 실패${NC}"
    echo -e "${RED}=========================================${NC}"
    echo ""
    echo "로그 확인:"
    echo "  docker-compose logs"
    echo ""
    exit 1
fi
