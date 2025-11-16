#!/bin/bash

echo "========================================="
echo "  Backend 디버깅 스크립트"
echo "========================================="
echo ""

# 색상
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}[1] 컨테이너 상태 확인${NC}"
echo "-----------------------------------"
docker ps -a | grep nas-backend

echo ""
echo -e "${BLUE}[2] 컨테이너 로그 (마지막 30줄)${NC}"
echo "-----------------------------------"
docker logs --tail 30 nas-backend 2>&1

echo ""
echo -e "${BLUE}[3] 환경변수 확인${NC}"
echo "-----------------------------------"
docker exec nas-backend env | grep -E "NAS_ROOT|PORT|DOCKER_HOST" 2>&1

echo ""
echo -e "${BLUE}[4] 마운트 확인${NC}"
echo "-----------------------------------"
docker exec nas-backend ls -la /nas-data 2>&1 | head -20

echo ""
echo -e "${BLUE}[5] /nas-data 디스크 사용량${NC}"
echo "-----------------------------------"
docker exec nas-backend df -h /nas-data 2>&1

echo ""
echo -e "${BLUE}[6] 백엔드 프로세스 확인${NC}"
echo "-----------------------------------"
docker exec nas-backend ps aux 2>&1

echo ""
echo -e "${BLUE}[7] 네트워크 확인${NC}"
echo "-----------------------------------"
echo "포트 8080 리스닝:"
docker exec nas-backend netstat -tlnp 2>/dev/null | grep 8080 || docker exec nas-backend ss -tlnp 2>/dev/null | grep 8080 || echo "netstat/ss 사용 불가"

echo ""
echo -e "${BLUE}[8] Health Check${NC}"
echo "-----------------------------------"
docker exec nas-backend wget -q -O- http://localhost:8080/health 2>&1 || \
docker exec nas-backend curl -s http://localhost:8080/health 2>&1 || \
echo -e "${RED}Health endpoint 접근 실패${NC}"

echo ""
echo -e "${BLUE}[9] API 테스트 (파일 목록)${NC}"
echo "-----------------------------------"
docker exec nas-backend wget -q -O- "http://localhost:8080/api/files?path=/" 2>&1 | head -20 || \
docker exec nas-backend curl -s "http://localhost:8080/api/files?path=/" 2>&1 | head -20 || \
echo -e "${RED}API 접근 실패${NC}"

echo ""
echo -e "${BLUE}[10] Docker 소켓 접근 확인${NC}"
echo "-----------------------------------"
docker exec nas-backend ls -la /var/run/docker.sock 2>&1

echo ""
echo "========================================="
echo -e "${YELLOW}호스트에서 API 테스트${NC}"
echo "========================================="
echo ""
echo "Backend Health:"
curl -s http://localhost:8081/health 2>&1 || echo -e "${RED}접근 실패${NC}"

echo ""
echo "Backend API:"
curl -s "http://localhost:8081/api/files?path=/" 2>&1 | head -20 || echo -e "${RED}접근 실패${NC}"

echo ""
echo "Docker API:"
curl -s http://localhost:8081/api/docker/containers 2>&1 | head -20 || echo -e "${RED}접근 실패${NC}"
