# 📝 Multithreaded Log Processor (Go)

Многопоточный обработчик логов веб-сервера, реализованный на Go с использованием
горутины, каналов и паттернов конкурентного программирования.

Проект демонстрирует:
- Worker Pool
- Pipeline (Fan-out / Fan-in)
- Использование context для отмены операций
- Корректную синхронизацию без гонок данных

## 📘 Требования

- Go 1.21 или выше
- CSV-файл с логами веб-сервера

## 🧩 Структура проекта
~~~
log-processor/
├── main.go
├── processor.go
├── processor_test.go
├── testdata/
│   └── logs.csv
├── go.mod
└── README.md
~~~

## 💾 Формат CSV
```
timestamp,ip,method,url,status,response_time
```

### Описание полей:

 - timestamp        — время запроса
 - ip               — IP адрес клиента
 - method           — HTTP метод
 - url              — путь запроса
 - status           — HTTP статус код
 - response_time    — время ответа (мс)

 ### Пример CSV
```
timestamp,ip,method,url,status,response_time
2024-01-15 10:30:00,192.168.1.100,GET,/api/users,200,150
2024-01-15 10:30:01,192.168.1.101,POST,/api/users,201,200
2024-01-15 10:30:02,192.168.1.100,GET,/api/users/123,404,50
2024-01-15 10:30:03,192.168.1.102,GET,/api/products,500,1500
2024-01-15 10:30:04,192.168.1.100,GET,/api/orders,200,100
2024-01-15 10:30:05,192.168.1.103,POST,/api/orders,201,250
2024-01-15 10:30:06,192.168.1.104,GET,/api/health,200,10
2024-01-15 10:30:07,192.168.1.105,GET,/api/reports,502,2000
2024-01-15 10:30:08,192.168.1.100,POST,/api/login,400,80
2024-01-15 10:30:09,192.168.1.106,GET,/api/invalid,404,40
2024-01-15 10:30:10,192.168.1.107,DELETE,/api/users/789,403,25
2024-01-15 10:30:11,192.168.1.100,PUT,/api/profile,200,180
2024-01-15 10:30:12,192.168.1.108,GET,/api/timeout,504,5000
2024-01-15 10:30:13,192.168.1.102,POST,/api/upload,413,300
2024-01-15 10:30:14,192.168.1.109,GET,/api/data,200,95
```

## 🧰 Запуск
```
go run -race . -file testdata/logs.csv
go run -race ./ -file testdata/logs.csv
```

С параметрами:
```
go run -race . -file testdata/logs.csv -workers 4 -top 5
go run -race ./ -file testdata/logs.csv -workers 4 -top 5
```

### Параметры командной строки

| Флаг | Описание | По умолчанию |
|------|----------|--------------|
| ```-file``` | CSV файл | testdata/logs.csv |
| ```-min-status``` | Мин. HTTP статус | 400 |
| ```-workers``` | Кол-во воркеров | 0 (CPU cores) |
| ```-top``` | Топ IP | 5 |

## ⚙️ Архитектура
~~~
CSV File
   ↓
readLogs
   ↓
processLogs (Worker Pool)
   ↓
filterLogs
   ↓
calculateStats
~~~

## 📄 Лицензия
Проект распространяется под лицензией MIT.
Вы можете свободно использовать, изменять и распространять этот код.

## 👨‍💻 Автор
ZeRg0912 - Сергей Полевой