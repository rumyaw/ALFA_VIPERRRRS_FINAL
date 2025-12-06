#!/bin/bash

# Скрипт для запуска всех компонентов проекта на удаленном сервере
# Использование: ./start-server.sh

echo "========================================="
echo "Запуск проекта ALFA на сервере"
echo "========================================="
echo ""

# Цвета для вывода
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Функция для проверки, запущен ли процесс на порту
check_port() {
    local port=$1
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1 ; then
        return 0
    else
        return 1
    fi
}

# Функция для ожидания готовности сервиса
wait_for_service() {
    local url=$1
    local name=$2
    local max_attempts=30
    local attempt=0
    
    echo -e "${YELLOW}Ожидание запуска $name...${NC}"
    while [ $attempt -lt $max_attempts ]; do
        if curl -s -f "$url" > /dev/null 2>&1; then
            echo -e "${GREEN}✓ $name готов!${NC}"
            return 0
        fi
        attempt=$((attempt + 1))
        sleep 1
    done
    echo -e "${RED}✗ $name не запустился за $max_attempts секунд${NC}"
    return 1
}

# 1. Проверка и запуск Ollama
echo -e "${YELLOW}[1/3] Проверка Ollama...${NC}"
if check_port 11434; then
    echo -e "${GREEN}✓ Ollama уже запущен на порту 11434${NC}"
else
    echo -e "${YELLOW}Запуск Ollama...${NC}"
    ollama serve > /dev/null 2>&1 &
    OLLAMA_PID=$!
    echo "Ollama запущен (PID: $OLLAMA_PID)"
    sleep 3
    wait_for_service "http://localhost:11434/api/tags" "Ollama"
fi

# Проверка наличия моделей
echo -e "${YELLOW}Проверка наличия моделей Ollama...${NC}"
if ollama list | grep -q "akdengi/saiga-llama3-8b"; then
    echo -e "${GREEN}✓ Модель akdengi/saiga-llama3-8b:latest найдена${NC}"
else
    echo -e "${YELLOW}Загрузка модели akdengi/saiga-llama3-8b:latest...${NC}"
    ollama pull akdengi/saiga-llama3-8b:latest
fi

if ollama list | grep -q "llama3.2-vision"; then
    echo -e "${GREEN}✓ Модель llama3.2-vision:11b найдена${NC}"
else
    echo -e "${YELLOW}Загрузка модели llama3.2-vision:11b...${NC}"
    ollama pull llama3.2-vision:11b
fi

echo ""

# 2. Запуск Backend
echo -e "${YELLOW}[2/3] Запуск Backend...${NC}"
if check_port 8080; then
    echo -e "${RED}✗ Порт 8080 уже занят!${NC}"
    echo "Остановите процесс на порту 8080 или измените PORT в .env"
    exit 1
fi

cd backend || exit 1

# Копирование конфигурации, если .env не существует
if [ ! -f .env ]; then
    if [ -f env.production ]; then
        echo -e "${YELLOW}Копирование env.production в .env...${NC}"
        cp env.production .env
    else
        echo -e "${YELLOW}Создание .env с настройками по умолчанию...${NC}"
        cat > .env << EOF
PORT=8080
DB_DIR=./database
UPLOADS_DIR=./uploads
OLLAMA_URL=http://localhost:11434/api/chat
OLLAMA_TEXT_MODEL=akdengi/saiga-llama3-8b:latest
OLLAMA_IMAGE_MODEL=llama3.2-vision:11b
CORS_ORIGINS=http://84.201.151.248:3000,http://localhost:3000
GIN_MODE=release
EOF
    fi
fi

# Создание необходимых директорий
mkdir -p database uploads

echo -e "${YELLOW}Запуск backend сервера...${NC}"
go run main.go > ../backend.log 2>&1 &
BACKEND_PID=$!
echo "Backend запущен (PID: $BACKEND_PID)"
cd ..

wait_for_service "http://localhost:8080/api/user" "Backend"
echo ""

# 3. Запуск Frontend
echo -e "${YELLOW}[3/3] Запуск Frontend...${NC}"
if check_port 3000; then
    echo -e "${RED}✗ Порт 3000 уже занят!${NC}"
    echo "Остановите процесс на порту 3000"
    exit 1
fi

cd frontend || exit 1

# Копирование конфигурации, если .env.local не существует
if [ ! -f .env.local ]; then
    if [ -f env.production ]; then
        echo -e "${YELLOW}Копирование env.production в .env.local...${NC}"
        cp env.production .env.local
    else
        echo -e "${YELLOW}Создание .env.local с настройками по умолчанию...${NC}"
        cat > .env.local << EOF
NEXT_PUBLIC_API_URL=http://84.201.151.248:8080/api
NODE_ENV=production
EOF
    fi
fi

# Проверка наличия node_modules
if [ ! -d "node_modules" ]; then
    echo -e "${YELLOW}Установка зависимостей frontend...${NC}"
    npm install
fi

echo -e "${YELLOW}Сборка frontend...${NC}"
npm run build

echo -e "${YELLOW}Запуск frontend сервера...${NC}"
npm start > ../frontend.log 2>&1 &
FRONTEND_PID=$!
echo "Frontend запущен (PID: $FRONTEND_PID)"
cd ..

wait_for_service "http://localhost:3000" "Frontend"
echo ""

# Сохранение PID процессов
echo "$OLLAMA_PID" > .ollama.pid
echo "$BACKEND_PID" > .backend.pid
echo "$FRONTEND_PID" > .frontend.pid

echo "========================================="
echo -e "${GREEN}Все сервисы запущены!${NC}"
echo "========================================="
echo ""
echo "Доступные сервисы:"
echo "  - Frontend:  http://84.201.151.248:3000"
echo "  - Backend:   http://84.201.151.248:8080"
echo "  - Ollama:    http://84.201.151.248:11434"
echo ""
echo "Логи:"
echo "  - Backend:   tail -f backend.log"
echo "  - Frontend:  tail -f frontend.log"
echo ""
echo "Для остановки используйте: ./stop-server.sh"
echo ""

