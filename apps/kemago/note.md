eyJhbGciOiJFZERTQSIsImtpZCI6IjZLR09raWRJWDJjdjBRZ2hYbHV0a3ZCNUhJM3YySFdqIn0.eyJpYXQiOjE3OTY3MjAyODEsIm5hbWUiOiJXYW5zaW5nIiwiZW1haWwiOiJ3YW5zaW5nMDFAZ21haWwuY29tIiwiZW1haWxWZXJpZmllZCI6ZmFsc2UsImltYWdlIjpudWxsLCJjcmVhdGVkQXQiOiIyMDI2LTExLTMwVDExOjE3OjQ2LjA2NFoiLCJ1cGRhdGVkQXQiOiIyMDI2LTExLTMwVDExOjE3OjQ2LjA2NFoiLCJpZCI6Ik5aaDNqM1RtR0xlbkVoczFEVzJaWmE0NWRhMDhDbHoxIiwic3ViIjoiTlpoM2ozVG1HTGVuRWhzMURXMlpaYTQ1ZGEwOENsejEiLCJleHAiOjE3OTczMjUwODEsImlzcyI6Imh0dHA6Ly8xOTIuMTY4LjEuMzU6MzAwMCIsImF1ZCI6Imh0dHA6Ly8xOTIuMTY4LjEuMzU6MzAwMCJ9.-K8ysshpNWbICf66LvnHLzCvqr1B37l6AVT0u1sBPwQxCubmlI5-8FAoQ1EBwdmOgz0uYxLzyTU3uhyep5dQDQ


mp4 path : /Users/onebluesky882/Downloads/sample-5s.mp4


curl -i -X POST http://127.0.0.1:8080/api/v1/upload/presign-url \

  -H "Content-Type: application/json" \

  -H "Authorization: Bearer eyJhbGciOiJFZERTQSIsImtpZCI6IjZLR09raWRJWDJjdjBRZ2hYbHV0a3ZCNUhJM3YySFdqIn0.eyJpYXQiOjE3OTY3MjAyODEsIm5hbWUiOiJXYW5zaW5nIiwiZW1haWwiOiJ3YW5zaW5nMDFAZ21haWwuY29tIiwiZW1haWxWZXJpZmllZCI6ZmFsc2UsImltYWdlIjpudWxsLCJjcmVhdGVkQXQiOiIyMDI2LTExLTMwVDExOjE3OjQ2LjA2NFoiLCJ1cGRhdGVkQXQiOiIyMDI2LTExLTMwVDExOjE3OjQ2LjA2NFoiLCJpZCI6Ik5aaDNqM1RtR0xlbkVoczFEVzJaWmE0NWRhMDhDbHoxIiwic3ViIjoiTlpoM2ozVG1HTGVuRWhzMURXMlpaYTQ1ZGEwOENsejEiLCJleHAiOjE3OTczMjUwODEsImlzcyI6Imh0dHA6Ly8xOTIuMTY4LjEuMzU6MzAwMCIsImF1ZCI6Imh0dHA6Ly8xOTIuMTY4LjEuMzU6MzAwMCJ9.-K8ysshpNWbICf66LvnHLzCvqr1B37l6AVT0u1sBPwQxCubmlI5-8FAoQ1EBwdmOgz0uYxLzyTU3uhyep5dQDQ" \

  -d '{
    "fileName": "sample-5s.mp4",
    "contentType": "video/mp4"
  }'


  curl -i -X POST http://127.0.0.1:8080/api/v1/upload/presign-url \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJFZERTQSIsImtpZCI6IjZLR09raWRJWDJjdjBRZ2hYbHV0a3ZCNUhJM3YySFdqIn0.eyJpYXQiOjE3OTY3MjAyODEsIm5hbWUiOiJXYW5zaW5nIiwiZW1haWwiOiJ3YW5zaW5nMDFAZ21haWwuY29tIiwiZW1haWxWZXJpZmllZCI6ZmFsc2UsImltYWdlIjpudWxsLCJjcmVhdGVkQXQiOiIyMDI2LTExLTMwVDExOjE3OjQ2LjA2NFoiLCJ1cGRhdGVkQXQiOiIyMDI2LTExLTMwVDExOjE3OjQ2LjA2NFoiLCJpZCI6Ik5aaDNqM1RtR0xlbkVoczFEVzJaWmE0NWRhMDhDbHoxIiwic3ViIjoiTlpoM2ozVG1HTGVuRWhzMURXMlpaYTQ1ZGEwOENsejEiLCJleHAiOjE3OTczMjUwODEsImlzcyI6Imh0dHA6Ly8xOTIuMTY4LjEuMzU6MzAwMCIsImF1ZCI6Imh0dHA6Ly8xOTIuMTY4LjEuMzU6MzAwMCJ9.-K8ysshpNWbICf66LvnHLzCvqr1B37l6AVT0u1sBPwQxCubmlI5-8FAoQ1EBwdmOgz0uYxLzyTU3uhyep5dQDQ" \
  -d '{
    "fileName": "story-test.jpg",
    "contentType": "image/jpeg",
    "size": 1024000
  }'


  curl -v -X PUT  "https://kemago-files.c40a6cc1eb575a43f79e9b4d9cc6a88d.r2.cloudflarestorage.com/NZh3j3TmGLenEhs1DW2ZZa45da08Clz1/01a25536-63a4-7505-9bb2-96f336decd5e?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=4c4eebad4a034af77026504539733eae%2F20261208%2Fauto%2Fs3%2Faws4_request&X-Amz-Date=20261208T103237Z&X-Amz-Expires=900&X-Amz-SignedHeaders=content-type%3Bhost&x-id=PutObject&X-Amz-Signature=a15416f704c31bc088c1969d83b2dbc3c7c083ce12e38cc96271bfa070de8a7a" \

  -H "Content-Type: image/jpeg" \

  --data-binary "@story-test.jpg"


  curl -v -X PUT \
  "https://kemago-files.c40a6cc1eb575a43f79e9b4d9cc6a88d.r2.cloudflarestorage.com/NZh3j3TmGLenEhs1DW2ZZa45da08Clz1/2026/12/01a25543-36a9-71f7-b200-af3964f3885f?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=4c4eebad4a034af77026504539733eae%2F20261208%2Fauto%2Fs3%2Faws4_request&X-Amz-Date=20261208T104637Z&X-Amz-Expires=900&X-Amz-SignedHeaders=content-type%3Bhost&x-id=PutObject&X-Amz-Signature=481213d8c7b694671678d0126a8e23cfae5f4ed305dac6a168af506796e67333" \
  -H "Content-Type: video/mp4" \
  --data-binary "@/Users/onebluesky882/Desktop/sample-5s.mp4"