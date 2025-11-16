#!/bin/bash

echo "========================================="
echo "  전체 서비스 진단"
echo "========================================="
echo ""

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}[1] 컨테이너 실행 상태${NC}"
echo "-----------------------------------"
docker ps -a --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"

echo ""
echo -e "${BLUE}[2] Backend 로그 (마지막 50줄)${NC}"
echo "-----------------------------------"
docker logs --tail 50 nas-backend 2>&1

echo ""
echo -e "${BLUE}[3] Frontend 로그 (마지막 30줄)${NC}"
echo "-----------------------------------"
docker logs --tail 30 nas-frontend 2>&1

echo ""
echo -e "${BLUE}[4] 네트워크 연결 테스트${NC}"
echo "-----------------------------------"
echo "Backend Health (호스트에서):"
curl -v http://localhost:8081/health 2>&1 | head -20

echo ""
echo "Backend Health (컨테이너 내부):"
docker exec nas-backend wget -q -O- http://localhost:8080/health 2>&1 || echo -e "${RED}실패${NC}"

echo ""
echo -e "${BLUE}[5] 포트 리스닝 확인${NC}"
echo "-----------------------------------"
echo "호스트 포트:"
netstat -tlnp 2>/dev/null | grep -E "8081|3001" || ss -tlnp 2>/dev/null | grep -E "8081|3001"

echo ""
echo "컨테이너 내부 포트 (Backend):"
docker exec nas-backend netstat -tlnp 2>/dev/null | grep 8080 || docker exec nas-backend ss -tlnp 2>/dev/null | grep 8080 || echo "확인 불가"

echo ""
echo -e "${BLUE}[6] DNS/네트워크 확인${NC}"
echo "-----------------------------------"
echo "Frontend → Backend 연결:"
docker exec nas-frontend ping -c 2 backend 2>&1 || docker exec nas-frontend ping -c 2 nas-backend 2>&1 || echo "ping 실패"

echo ""
echo "Frontend → Backend HTTP:"
docker exec nas-frontend wget -q -O- http://backend:8080/health 2>&1 || echo -e "${RED}HTTP 연결 실패${NC}"

echo ""
echo -e "${BLUE}[7] 브라우저 접속 테스트 URL${NC}"
echo "-----------------------------------"
echo "Frontend: http://$(hostname -I | awk '{print $1}'):3001"
echo "Backend API: http://$(hostname -I | awk '{print $1}'):8081/health"
echo ""
echo "브라우저에서 위 URL로 접속해보세요!"

echo ""
echo -e "${BLUE}[8] Frontend 환경변수${NC}"
echo "-----------------------------------"
docker exec nas-frontend env | grep REACT_APP || echo "환경변수 없음"

echo ""
echo -e "${BLUE}[9] nginx 설정 확인 (Frontend)${NC}"
echo "-----------------------------------"
docker exec nas-frontend cat /etc/nginx/conf.d/default.conf 2>/dev/null || \
docker exec nas-frontend cat /etc/nginx/nginx.conf 2>/dev/null | grep -A 10 "location /api"

echo ""
echo "========================================="
echo -e "${YELLOW}진단 요약${NC}"
echo "========================================="
echo ""
echo "1. 위 로그에서 'error', 'fail', 'refused' 키워드를 찾아보세요"
echo "2. Backend가 8080 포트에서 리스닝 중인지 확인하세요"
echo "3. Frontend가 Backend를 찾을 수 있는지 확인하세요"
echo "4. 브라우저 개발자도구(F12) Network 탭을 확인하세요"
