# go-async-travel 

**go-async-travel** — это консольное приложение на Go, которое помогает исследовать мир.  
Введите название места, и программа найдет его координаты, получит погоду и список интересных мест поблизости — всё параллельно, без ожиданий.

---

## Возможности

- Геокодирование через **GraphHopper API**
- Погода из **OpenWeather**
- Список интересных мест с описаниями из **Wikipedia**
- Асинхронная обработка запросов с помощью **goroutines**, `sync.WaitGroup` и `errgroup`
- Демонстрация простого, но эффективного подхода к concurrency в Go

---

## Пример использования

```bash
go run main.go <место>
```
## Пример
```bash
go run main.go Paris
```

## Вывод:
```
Found location: Paris (lat: 48.8589, lon: 2.3200)

Weather in Paris: 14.6°C, light rain

Top interesting places:
- Hôtel de Brienne: The Hôtel de Brienne (French pronunciation: [otɛl d(ə) bʁijɛn]) is an 18th-century...
```
## Установка и настройка
1.	Установите Go (версия ≥ 1.21)
2.	Клонируйте репозиторий:
```bash
git clone https://github.com/ArtiomVlasov/go-async-travel.git
cd go-async-travel
```
3. Получите ключи api graphhopper и openweather
4. Создайте файл .env в корне проекта и напишите туда:
```
GRAPHHOPPER_API_KEY=<твой ключ>
OPENWEATHER_API_KEY=<твой ключ> 
```
4.	Запустите:
```
go run main.go Tokyo
```