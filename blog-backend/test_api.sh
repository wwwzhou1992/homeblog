#!/bin/bash

# 测试API脚本

echo "=== 测试用户注册 ==="
curl -X POST http://localhost:8081/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123","email":"test@example.com"}'

echo -e "\n\n=== 测试用户登录 ==="
curl -X POST http://localhost:8081/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'

echo -e "\n\n=== 请复制上面返回的token，并替换下面命令中的YOUR_TOKEN ==="

echo -e "\n=== 测试创建文章 ==="
curl -X POST http://localhost:8081/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"title":"我的第一篇博客","content":"这是博客的内容"}'

echo -e "\n\n=== 测试获取所有文章 ==="
curl -X GET http://localhost:8081/posts

echo -e "\n\n=== 测试创建评论 ==="
curl -X POST http://localhost:8081/posts/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"content":"这是一条测试评论"}'

echo -e "\n\n=== 测试获取文章评论 ==="
curl -X GET http://localhost:8081/posts/1/comments