# Build Tracker Microservice

CI/CD 빌드 결과를 추적하는 간단한 마이크로서비스입니다.

## 🛠 기술 스택

- Golang + Gin
- MySQL 8.0
- GORM
- Docker + Docker Compose

## 🚀 실행 방법

```bash
git clone <this-repo>
cd build-tracker
docker-compose up --build
```

## 📦 API 사용 예시

### 1. 빌드 생성

```bash
curl -X POST http://localhost:8080/builds \
-H "Content-Type: application/json" \
-d '{
  "commit_id": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
  "docker_tag": "my-app:1.0.0",
  "status": "PENDING"
}'
```

### 2. 빌드 조회

```bash
curl http://localhost:8080/builds/1
```

### 3. 빌드 수정

```bash
curl -X PUT http://localhost:8080/builds/1 \
-H "Content-Type: application/json" \
-d '{
  "status": "SUCCESS"
}'
```

### 4. 빌드 삭제

```bash
curl -X DELETE http://localhost:8080/builds/1
```
