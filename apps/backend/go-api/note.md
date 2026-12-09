curl -v -X PUT \
  "https://kemago-files.c40a6cc1eb575a43f79e9b4d9cc6a88d.r2.cloudflarestorage.com/NZh3j3TmGLenEhs1DW2ZZa45da08Clz1/2026/12/01a25a91-28b3-7a41-b030-93654091c371?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=4c4eebad4a034af77026504539733eae%2F20261209%2Fauto%2Fs3%2Faws4_request&X-Amz-Date=20261209T112952Z&X-Amz-Expires=900&X-Amz-SignedHeaders=content-type%3Bhost&x-id=PutObject&X-Amz-Signature=3601394b964e8304c2c233b772a48b8a17bb9a43a99d1bd346cef008646677a4" \
  -H "Content-Type: video/mp4" \
  --data-binary "@/Users/onebluesky882/Desktop/sample-5s.mp4"