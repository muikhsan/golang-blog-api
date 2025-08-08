#!/bin/bash

# Blog API Test Script
# Make sure the API is running on http://localhost:8888

API_URL="http://localhost:8888"

echo "=== Testing Blog API ==="
echo

# Test 1: Create a blog post
echo "1. Creating a new blog post..."
CREATE_RESPONSE=$(curl -s -X POST $API_URL/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Blog Post",
    "content": "This is the content of my first blog post about Go and MongoDB.",
    "category": "Technology",
    "tags": ["Go", "MongoDB", "API", "Programming"]
  }')

echo "Response: $CREATE_RESPONSE"
echo

# Extract the ID from the response (assuming JSON format)
POST_ID=$(echo $CREATE_RESPONSE | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
echo "Created post with ID: $POST_ID"
echo

# Test 2: Get all posts
echo "2. Getting all blog posts..."
curl -s -X GET $API_URL/posts | jq '.' || echo "Response: $(curl -s -X GET $API_URL/posts)"
echo
echo

# Test 3: Get the specific post
if [ ! -z "$POST_ID" ]; then
    echo "3. Getting the specific blog post..."
    curl -s -X GET $API_URL/posts/$POST_ID | jq '.' || echo "Response: $(curl -s -X GET $API_URL/posts/$POST_ID)"
    echo
    echo
fi

# Test 4: Create another blog post
echo "4. Creating another blog post..."
CREATE_RESPONSE2=$(curl -s -X POST $API_URL/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learning Go-Zero Framework",
    "content": "Go-Zero is a powerful microservice framework for Go that makes it easy to build scalable APIs.",
    "category": "Tutorial",
    "tags": ["Go-Zero", "Microservices", "Framework"]
  }')

echo "Response: $CREATE_RESPONSE2"
echo

# Test 5: Search posts
echo "5. Searching for posts with term 'Go'..."
curl -s -X GET "$API_URL/posts?term=Go" | jq '.' || echo "Response: $(curl -s -X GET "$API_URL/posts?term=Go")"
echo
echo

# Test 6: Update the first post
if [ ! -z "$POST_ID" ]; then
    echo "6. Updating the first blog post..."
    curl -s -X PUT $API_URL/posts/$POST_ID \
      -H "Content-Type: application/json" \
      -d '{
        "title": "My Updated First Blog Post",
        "content": "This is the updated content of my first blog post. Now it includes more information about RESTful APIs!",
        "category": "Technology",
        "tags": ["Go", "MongoDB", "API", "Programming", "Updated"]
      }' | jq '.' || echo "Response: $(curl -s -X PUT $API_URL/posts/$POST_ID -H "Content-Type: application/json" -d '{...}')"
    echo
    echo
fi

# Test 7: Get all posts again to see the update
echo "7. Getting all posts again to see the update..."
curl -s -X GET $API_URL/posts | jq '.' || echo "Response: $(curl -s -X GET $API_URL/posts)"
echo
echo

# Test 8: Delete the first post
if [ ! -z "$POST_ID" ]; then
    echo "8. Deleting the first blog post..."
    DELETE_RESPONSE=$(curl -s -w "HTTP_CODE:%{http_code}" -X DELETE $API_URL/posts/$POST_ID)
    echo "Response: $DELETE_RESPONSE"
    echo
fi

# Test 9: Try to get the deleted post (should return 404)
if [ ! -z "$POST_ID" ]; then
    echo "9. Trying to get the deleted post (should return 404)..."
    curl -s -w "HTTP_CODE:%{http_code}" -X GET $API_URL/posts/$POST_ID
    echo
    echo
fi

# Test 10: Get all posts to confirm deletion
echo "10. Getting all posts to confirm deletion..."
curl -s -X GET $API_URL/posts | jq '.' || echo "Response: $(curl -s -X GET $API_URL/posts)"
echo

echo "=== API Testing Complete ==="
