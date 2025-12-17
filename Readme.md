<h2>Запуск проекта</h2>

<h3>Требования</h3>
<ul>
  <li>Go 1.23+</li>
  <li>Docker и Docker Compose</li>
  <li>Make (опционально, если используется Makefile)</li>
</ul>

<h3>1. Настройка переменных окружения</h3>
<p>Файл <code>.env</code> уже содержиться в корне проекта для быстрой проверки тестового задания со следующим содержимым:</p>
<pre><code>ENV=local

HTTP_PORT=8080
HTTP_READ_TIMEOUT=10s
HTTP_WRITE_TIMEOUT=10s
HTTP_SHUTDOWN_TIMEOUT=10s

POSTGRES_HOST=pg-local
POSTGRES_PORT=5432
POSTGRES_DATABASE=postgres
POSTGRES_USER=postgres
POSTGRES_PASSWORD=1
POSTGRES_SSL_MODE=disable
</code></pre>

<h3>2. Запуск приложения</h3>
<p>Приложение будет доступно по адресам:</p>
<ul>
  <li>API: <a href="http://localhost:8080" target="_blank">http://localhost:8080</a></li>
  <li>Swagger UI: <a href="http://localhost:8080/swagger/index.html" target="_blank">http://localhost:8080/swagger/index.html</a></li>
</ul>

<h4>3. Запуск</h4>
<pre><code>make dockerRun
</code></pre>

<h3>4. Остановка и удаление</h3>
<pre><code>make dockerClear </code></pre>

<h3>5. Тесты</h3> 
<p>Для запуска всех тестов выполните:</p> 
<pre><code>go test -v -cover -coverpkg ./... ./... </code></pre>