#!/bin/bash

echo "🚀 Starting QNA API Test Suite"
echo "======================================"

BASE_URL="http://localhost:8080"

check_response() {
    if [ $1 -eq 0 ]; then
        echo "✅ Success: $2"
    else
        echo "❌ Error: $2"
        exit 1
    fi
}

# 1. Создание вопроса
echo "1. Creating question..."
QUESTION_RESPONSE=$(curl -s -X POST "$BASE_URL/questions" \
  -H "Content-Type: application/json" \
  -d '{"text": "How to test REST API?"}' \
  -w "%{http_code}")

HTTP_CODE=${QUESTION_RESPONSE: -3}
RESPONSE_BODY=${QUESTION_RESPONSE%???}

if [ "$HTTP_CODE" -eq 201 ]; then
    echo "✅ Question created successfully"
    QUESTION_ID=$(echo $RESPONSE_BODY | jq -r '.id')
    echo "   Question ID: $QUESTION_ID"
else
    echo "❌ Failed to create question. HTTP Code: $HTTP_CODE"
    exit 1
fi

# 2. Получение всех вопросов
echo "2. Getting all questions..."
curl -s -X GET "$BASE_URL/questions" | jq .
check_response $? "Get all questions"

# 3. Создание ответа
echo "3. Creating answer..."
ANSWER_RESPONSE=$(curl -s -X POST "$BASE_URL/questions/$QUESTION_ID/answers" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test-user-001",
    "text": "You can use curl, Postman or write automated tests"
  }' \
  -w "%{http_code}")

HTTP_CODE=${ANSWER_RESPONSE: -3}
if [ "$HTTP_CODE" -eq 201 ]; then
    echo "✅ Answer created successfully"
    ANSWER_ID=$(echo ${ANSWER_RESPONSE%???} | jq -r '.id')
    echo "   Answer ID: $ANSWER_ID"
else
    echo "❌ Failed to create answer. HTTP Code: $HTTP_CODE"
    exit 1
fi

# 4. Получение вопроса с ответами
echo "4. Getting question with answers..."
curl -s -X GET "$BASE_URL/questions/$QUESTION_ID" | jq .
check_response $? "Get question with answers"

# 5. Получение ответа
echo "5. Getting answer..."
curl -s -X GET "$BASE_URL/answers/$ANSWER_ID" | jq .
check_response $? "Get answer"

echo "======================================"
echo "🎉 All tests passed! API is working correctly."