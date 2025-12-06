#!/bin/bash

# Скрипт для остановки всех компонентов проекта
# Использование: ./stop-server.sh

echo "========================================="
echo "Остановка проекта ALFA"
echo "========================================="
echo ""

# Цвета для вывода
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Функция для остановки процесса по PID
stop_process() {
    local pid_file=$1
    local name=$2
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        if ps -p "$pid" > /dev/null 2>&1; then
            echo -e "${YELLOW}Остановка $name (PID: $pid)...${NC}"
            kill "$pid" 2>/dev/null
            sleep 2
            if ps -p "$pid" > /dev/null 2>&1; then
                echo -e "${YELLOW}Принудительная остановка $name...${NC}"
                kill -9 "$pid" 2>/dev/null
            fi
            echo -e "${GREEN}✓ $name остановлен${NC}"
            rm -f "$pid_file"
        else
            echo -e "${YELLOW}$name уже не запущен${NC}"
            rm -f "$pid_file"
        fi
    else
        echo -e "${YELLOW}Файл PID для $name не найден${NC}"
    fi
}

# Остановка по портам (на случай, если PID файлы отсутствуют)
stop_by_port() {
    local port=$1
    local name=$2
    
    local pid=$(lsof -ti:$port 2>/dev/null)
    if [ -n "$pid" ]; then
        echo -e "${YELLOW}Остановка $name на порту $port (PID: $pid)...${NC}"
        kill "$pid" 2>/dev/null
        sleep 2
        if lsof -ti:$port > /dev/null 2>&1; then
            kill -9 "$pid" 2>/dev/null
        fi
        echo -e "${GREEN}✓ $name остановлен${NC}"
    fi
}

# Остановка Frontend
echo "[1/3] Остановка Frontend..."
stop_process ".frontend.pid" "Frontend"
stop_by_port 3000 "Frontend"

# Остановка Backend
echo ""
echo "[2/3] Остановка Backend..."
stop_process ".backend.pid" "Backend"
stop_by_port 8080 "Backend"

# Остановка Ollama (осторожно - может остановить другие Ollama процессы)
echo ""
echo "[3/3] Остановка Ollama..."
stop_process ".ollama.pid" "Ollama"
# Не останавливаем Ollama по порту, так как он может использоваться другими процессами

echo ""
echo "========================================="
echo -e "${GREEN}Все сервисы остановлены!${NC}"
echo "========================================="

