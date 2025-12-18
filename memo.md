# Update
```bash
curl -X POST http://localhost:9090/api/items \
     -H "Content-Type: application/json" \
     -d '{"id": "3", "title": "Green Tea", "price": 600}'
```

# Delete
```bash
curl -X PUT http://localhost:9090/api/items/2 \
     -H "Content-Type: application/json" \
     -d '{"title": "Premium Green Tea", "price": 900}'
```

# Delete
```bash
curl -X DELETE http://localhost:9090/api/items/3
```