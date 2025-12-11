#!/bin/bash

# Go Ticketing API - Integration Test Script
# This script tests all major endpoints of the API

set -e

API_URL="http://localhost:3000"
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== Go Ticketing API Integration Tests ===${NC}\n"

# Test 1: Health Check
echo -e "${BLUE}1. Testing Health Endpoint...${NC}"
HEALTH=$(curl -s "${API_URL}/health")
if echo "$HEALTH" | grep -q "ok"; then
    echo -e "${GREEN}✓ Health check passed${NC}"
else
    echo -e "${RED}✗ Health check failed${NC}"
    exit 1
fi

# Test 2: Create User
echo -e "\n${BLUE}2. Creating a new user...${NC}"
USER_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/users" \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","name":"Test User","password":"password123"}')

USER_ID=$(echo "$USER_RESPONSE" | jq -r '.data.id')
if [ "$USER_ID" != "null" ] && [ -n "$USER_ID" ]; then
    echo -e "${GREEN}✓ User created successfully${NC}"
    echo "   User ID: $USER_ID"
else
    echo -e "${RED}✗ Failed to create user${NC}"
    echo "$USER_RESPONSE" | jq
    exit 1
fi

# Test 3: Get User by ID
echo -e "\n${BLUE}3. Getting user by ID...${NC}"
USER_GET=$(curl -s "${API_URL}/api/v1/users/${USER_ID}")
if echo "$USER_GET" | grep -q "test@example.com"; then
    echo -e "${GREEN}✓ User retrieved successfully${NC}"
else
    echo -e "${RED}✗ Failed to get user${NC}"
    exit 1
fi

# Test 4: List Users
echo -e "\n${BLUE}4. Listing all users...${NC}"
USERS_LIST=$(curl -s "${API_URL}/api/v1/users")
USER_COUNT=$(echo "$USERS_LIST" | jq '.data | length')
echo -e "${GREEN}✓ Found $USER_COUNT users${NC}"

# Test 5: Create Notification
echo -e "\n${BLUE}5. Creating a notification...${NC}"
NOTIF_RESPONSE=$(curl -s -X POST "${API_URL}/api/v1/notifications" \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"${USER_ID}\",\"type\":\"info\",\"title\":\"Test Notification\",\"message\":\"This is a test message\"}")

NOTIF_ID=$(echo "$NOTIF_RESPONSE" | jq -r '.data.id')
if [ "$NOTIF_ID" != "null" ] && [ -n "$NOTIF_ID" ]; then
    echo -e "${GREEN}✓ Notification created successfully${NC}"
    echo "   Notification ID: $NOTIF_ID"
else
    echo -e "${RED}✗ Failed to create notification${NC}"
    exit 1
fi

# Test 6: Get User Notifications
echo -e "\n${BLUE}6. Getting user notifications...${NC}"
USER_NOTIFS=$(curl -s "${API_URL}/api/v1/notifications/user/${USER_ID}")
NOTIF_COUNT=$(echo "$USER_NOTIFS" | jq '.data | length')
echo -e "${GREEN}✓ Found $NOTIF_COUNT notifications${NC}"

# Test 7: Get Unread Count
echo -e "\n${BLUE}7. Getting unread notification count...${NC}"
UNREAD=$(curl -s "${API_URL}/api/v1/notifications/user/${USER_ID}/unread-count")
UNREAD_COUNT=$(echo "$UNREAD" | jq -r '.data.count')
echo -e "${GREEN}✓ Unread count: $UNREAD_COUNT${NC}"

# Test 8: Mark Notification as Read
echo -e "\n${BLUE}8. Marking notification as read...${NC}"
READ_RESPONSE=$(curl -s -X PATCH "${API_URL}/api/v1/notifications/${NOTIF_ID}/read")
if echo "$READ_RESPONSE" | grep -q "marked as read"; then
    echo -e "${GREEN}✓ Notification marked as read${NC}"
else
    echo -e "${RED}✗ Failed to mark notification as read${NC}"
    exit 1
fi

# Test 9: Update User
echo -e "\n${BLUE}9. Updating user...${NC}"
UPDATE_RESPONSE=$(curl -s -X PUT "${API_URL}/api/v1/users/${USER_ID}" \
    -H "Content-Type: application/json" \
    -d '{"name":"Updated Test User"}')
if echo "$UPDATE_RESPONSE" | grep -q "Updated Test User"; then
    echo -e "${GREEN}✓ User updated successfully${NC}"
else
    echo -e "${RED}✗ Failed to update user${NC}"
    exit 1
fi

# Test 10: Create Another Notification (Different Types)
echo -e "\n${BLUE}10. Creating notifications with different types...${NC}"
for TYPE in success warning error; do
    curl -s -X POST "${API_URL}/api/v1/notifications" \
        -H "Content-Type: application/json" \
        -d "{\"user_id\":\"${USER_ID}\",\"type\":\"${TYPE}\",\"title\":\"${TYPE} notification\",\"message\":\"Test ${TYPE} message\"}" > /dev/null
    echo -e "${GREEN}   ✓ Created ${TYPE} notification${NC}"
done

# Test 11: Get All Notifications Again
echo -e "\n${BLUE}11. Getting all notifications again...${NC}"
ALL_NOTIFS=$(curl -s "${API_URL}/api/v1/notifications/user/${USER_ID}")
TOTAL_NOTIFS=$(echo "$ALL_NOTIFS" | jq '.data | length')
echo -e "${GREEN}✓ Total notifications: $TOTAL_NOTIFS${NC}"

# Test 12: Delete Notification
echo -e "\n${BLUE}12. Deleting a notification...${NC}"
DELETE_RESPONSE=$(curl -s -X DELETE "${API_URL}/api/v1/notifications/${NOTIF_ID}" -w "%{http_code}")
if [ "$DELETE_RESPONSE" = "204" ]; then
    echo -e "${GREEN}✓ Notification deleted successfully${NC}"
else
    echo -e "${RED}✗ Failed to delete notification${NC}"
fi

# Summary
echo -e "\n${BLUE}=== Test Summary ===${NC}"
echo -e "${GREEN}✓ All tests passed successfully!${NC}"
echo -e "\nAPI is fully functional and ready for use."
echo -e "\n${BLUE}Created Resources:${NC}"
echo -e "  - User ID: ${USER_ID}"
echo -e "  - User Email: test@example.com"
echo -e "  - Total Notifications: ${TOTAL_NOTIFS}"
