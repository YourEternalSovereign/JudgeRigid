# Развёртывание JudgeRigid

Nginx раздаёт `frontend/dist` из Docker-образа и проксирует `/api/...` к Go API, убирая префикс `/api`. Браузер обращается к фронтенду и API через один HTTPS-адрес.

## Запуск с чистой машины

Для полной установки используйте Linux с cgroup v2 и systemd с поддержкой `DelegateSubgroup`. Для Debian 13 понадобятся Docker Engine с Compose, Git, OpenSSL, компилятор и библиотеки воркера. На машине с Linux-контейнерами можно отдельно выполнить `./scripts/check` из [корня проекта](../README.md). Этот стенд сам подготавливает учебную группу и тестовые сертификаты.

Склонируйте репозиторий, перейдите в его корень и подготовьте пароли PostgreSQL. Команда дописывает отсутствующие значения в `.env` и выставляет права `0600`.

```sh
./scripts/setup-secrets
```

После миграций сервис `db-roles` настраивает отдельные учётные записи API, relay, воркера и очистки. Пароль `JUDGE_DB_PASSWORD` используют PostgreSQL, миграции и настройка ролей. Передайте на хост воркера только его собственный пароль.

Для локального HTTPS выпустите сертификат с именем `localhost`.

```sh
mkdir -p deploy/nginx/tls
(
  umask 077
  openssl req -x509 -newkey rsa:2048 -sha256 -noenc -days 30 \
    -subj /CN=localhost -addext 'subjectAltName=DNS:localhost' \
    -addext 'basicConstraints=critical,CA:FALSE' -addext 'extendedKeyUsage=serverAuth' \
    -keyout deploy/nginx/tls/privkey.pem -out deploy/nginx/tls/fullchain.pem
)
docker compose --profile web --profile observability up -d --build
curl --cacert deploy/nginx/tls/fullchain.pem https://localhost:8443/api/health/ready
```

Откройте `https://localhost:8443`. HTTP на порту `8081` перенаправляет сюда. При использовании самоподписанного сертификата браузеру нужно отдельно доверить его. `docker compose --profile web down` останавливает сервисы и сохраняет данные в томах.

После миграций Compose загружает `backend/seed/alic-catalog.sql`. В каталоге 169 задач Alic, из которых 56 имеют автопроверку. Для темы «Работа с файлами» в источнике есть условия и иллюстрация, но тесты отсутствуют. Повторный импорт сохраняет существующие версии задач, кроме предусмотренных обновлений устаревших версий пилотного каталога. API запускается после завершения импорта.

Для Grafana задайте `JUDGE_GRAFANA_PASSWORD` в `.env` перед первым запуском профиля `observability`. Дашборд доступен на `http://127.0.0.1:3000/d/judge-overview`. Диагностика очереди описана в [инструкции оператора](../docs/operations.md).

Для работы над фронтендом запустите `npm run dev` в папке `frontend`. Vite проксирует запросы `/api/…` в локальный Go API на порту `8080`. Если API запущен на другом порту, укажите его адрес в `JUDGE_API_TARGET` при запуске Vite.

### Установка воркера на Debian 13

Из корня репозитория соберите воркер и установите его с NsJail, чекером и профилем компиляции.

```sh
sudo apt-get update
sudo apt-get install -y g++ libc6-dev libnl-route-3-200 libprotobuf32t64
docker build -f Dockerfile.worker -t judgerigid-worker:local .
sudo install -d -m 0755 /opt/judgerigid
runtime=$(mktemp -d)
container=$(docker create judgerigid-worker:local)
docker cp "$container:/opt/judgerigid/." "$runtime/"
docker rm "$container"
sudo install -m 0755 "$runtime"/worker "$runtime"/nsjail "$runtime"/alic_iotest_v1 /opt/judgerigid/
sudo install -m 0644 "$runtime"/cpp_compile.cfg /opt/judgerigid/
rm -r "$runtime"
getent passwd judgerigid >/dev/null || sudo useradd --system --user-group --shell /usr/sbin/nologin judgerigid
sudo install -d -m 0700 /etc/judgerigid
sudo install -m 0600 deploy/worker.env.example /etc/judgerigid/worker-1.env
sudoedit /etc/judgerigid/worker-1.env
sudo install -m 0644 deploy/judgerigid-worker@.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now judgerigid-worker@1.service
systemctl status judgerigid-worker@1.service
```

Укажите в `PGPASSWORD` значение `JUDGE_WORKER_DB_PASSWORD` из `.env`. Пользователь в `DATABASE_URL` — `judge_worker`. После старта воркера в метрике `judgerigid_workers_available` должна появиться единица. После настройки Brevo и первой группы зарегистрируйте ученика, отправьте решение к задаче с автопроверкой и откройте вердикт в разделе «Посылки».

## Публикация на Linux

Подготовьте постоянно включённый Linux-сервер с публичным IPv4 и cgroup v2. Проверьте доступ к серверу и откройте для сайта порты TCP 80 и 443. После этого в DNS домена направьте A-запись на IPv4 сервера. Для JudgeRigid это `igeu-judge.ru`. Для отправки почты сохраните TXT Brevo, обе записи DKIM и запись DMARC.

Выпустите общедоверенный TLS-сертификат для домена. Перед запуском Nginx положите файлы сертификата и ключа в каталог, который будет смонтирован в контейнер. Если удостоверяющий центр выдал симлинки в отдельный архив, скопируйте их содержимое в этот каталог через deploy hook при выпуске и продлении сертификата.

Для публичного адреса добавьте в `.env` имя из DNS и путь к сертификату, выпущенному для этого имени. В каталоге должны лежать `fullchain.pem` и `privkey.pem`. При обновлении сертификата перезагрузите конфигурацию командой `docker compose exec web nginx -s reload`.

```dotenv
JUDGE_PUBLIC_HOST=judge.example.org
JUDGE_WEB_LISTEN_ADDRESS=0.0.0.0
JUDGE_WEB_HTTP_PORT=80
JUDGE_WEB_HTTPS_PORT=443
JUDGE_TLS_DIR=/etc/judgerigid/tls
```

Поднимите Compose той же командой с профилем `web`. После проверки публичного HTTPS можно задать `JUDGE_HSTS_HEADER=max-age=86400`. Порты API, PostgreSQL и Kafka для воркера публикуются только на loopback. Redis доступен через внутреннюю сеть Compose.

На хосте разместите `worker`, `nsjail`, `alic_iotest_v1` и `cpp_compile.cfg` в `/opt/judgerigid` и загрузите [unit systemd](judgerigid-worker@.service). В `/etc/judgerigid/worker-1.env` задайте параметры по [примеру конфигурации](worker.env.example) с правами `0600`. После выполнения миграций включите сервис `sudo systemctl enable --now judgerigid-worker@1.service`. Воркерам нужен Linux с cgroup v2 и установленным C++23 toolchain.

Компиляция ограничена отдельно. Время из условия задачи применяется к каждому тесту. Общий технический бюджет попытки рассчитывается по числу тестов, компиляции и сравнению вывода. Если этот бюджет исчерпан, воркер записывает ошибку инфраструктуры и повторяет попытку по правилам очереди.

Миграция `00011` создаёт профиль `cpp23-nsjail-v1`. API и воркер разрешают его в один числовой ID в PostgreSQL при старте. Если существующее развёртывание использует отдельный профиль с ожидающими посылками, сохраните прежний `JUDGE_EXECUTION_PROFILE_ID` в `.env` Compose и в окружении каждого воркера. Числовой ID имеет приоритет над ключом. При изменении порта PostgreSQL или Kafka обновите соответствующие адреса в окружении воркера.

### Обновление существующей установки

1. Сделайте бэкап. Запустите `./scripts/setup-secrets`, чтобы добавить отдельные пароли.
2. Пересоберите образы и примените миграции до `00019_retention_and_replay.sql` включительно. Запустите `db-roles` командой `docker compose up db-roles` либо поднимите стек с нужными профилями. API и relay дождутся настройки прав.
3. Пересоберите и установите воркер с новым статически собранным чекером. В окружении воркера замените старого пользователя на `judge_worker` и пароль на `JUDGE_WORKER_DB_PASSWORD`. При нескольких воркерах перезапускайте по одному и проверяйте доступность и вердикт контрольной посылки.
4. Выполните предварительный просмотр хранения командой из инструкции оператора. Профиль `retention` включите после проверки результата и бэкапа.

## Подтверждение регистрации по почте

1. В Brevo создайте подтверждённого отправителя и API-ключ с доступом к транзакционной почте. Для собственного адреса отправки подтвердите домен в разделе **Senders, Domains, IPs**. Сайт и почтовый домен настраиваются отдельно.
2. Добавьте в корневой `.env` три переменные. Значение `JUDGE_EMAIL_CODE_SECRET` сгенерируйте командой `openssl rand -hex 32`. Храните его вместе с остальными секретами API. Изменение секрета аннулирует уже выданные коды.
3. Примените миграцию и обновите API и фронтенд командой `docker compose --profile web up -d --build`. Проверьте регистрацию через HTTPS.

```dotenv
BREVO_API_KEY=ключ_из_Brevo
BREVO_SENDER_EMAIL=noreply@igeu-judge.ru
JUDGE_EMAIL_CODE_SECRET=64_шестнадцатеричных_символа
```

Код действует до 10 минут. Повторная отправка доступна через 60 секунд. После пяти неверных попыток нужен новый код. Незавершённая регистрация действует один час. Если все три переменные пусты, вход в существующие аккаунты доступен, а регистрация возвращает `503`.

Когда сайт доступен по HTTPS, задайте `JUDGE_PUBLIC_HOST=igeu-judge.ru` в том же `.env`. В письме появится кнопка «Открыть JudgeRigid». Код нужно ввести во вкладке, где началась регистрация.

## Группы и панель проверяющих

Сначала заведите учебные группы и выберите для каждой проверяющего с подтверждённым аккаунтом. После этого курс и группа появятся в регистрации. Уже созданные аккаунты продолжают работать. Журнал проверяющего использует группу, сохранённую при отправке решения. Администратор видит также историю аккаунтов, созданных до введения групп.

Каталог общий для всех групп. При публикации создаётся новая версия задачи с собственными тестами и примерами. Снятие темы с публикации скрывает её задачи из каталога и сохраняет историю проверок.

Панель доступна по `https://localhost:9443/admin`. Для локальной установки с готовыми сертификатами запустите оба профиля.

```sh
docker compose --profile web --profile admin up -d --build
```

Положите публичный сертификат CA для клиентских сертификатов в `deploy/nginx/admin-trust/client-ca.pem` или задайте `JUDGE_ADMIN_CA_DIR` с таким файлом. Nginx получает только публичный сертификат CA. Храните ключ CA и клиентские ключи отдельно. Файлы локальной выдачи в `deploy/nginx/admin-client` исключены из Git.

Клиентский сертификат должен иметь назначение `clientAuth`. Импортируйте его вместе с приватным ключом в браузер. Войдите по почте аккаунта, которому назначен отпечаток сертификата. Первого администратора создаёт оператор PostgreSQL по инструкции ниже. Для последующих привязок откройте «Группы» → «Клиентские сертификаты» и загрузите публичный сертификат .pem, .crt или .cer. Панель вычислит отпечаток и добавит сертификат в список, где его можно отозвать. Файл .p12 с приватным ключом предназначен для импорта проверяющим в браузер. При настройке первого администратора отпечаток можно получить командой:

```sh
openssl x509 -in reviewer.pem -noout -fingerprint -sha256
```

Внешний сайт и панель используют одну учётную запись и один хост. По умолчанию порт панели открыт только на localhost. Чтобы предоставить доступ с других машин, задайте `JUDGE_ADMIN_LISTEN_ADDRESS` на нужный интерфейс. Для публичного развёртывания замените локальный клиентский CA, назначьте реальных проверяющих и настройте срок действия и отзыв клиентских сертификатов.

### Первый администратор на новом стенде

Получите у внутреннего CA клиентский сертификат с назначением `clientAuth`. Для локального стенда выпустите короткоживущий сертификат командой ниже. Сертификат сайта должен быть уже создан по инструкции выше.

```sh
umask 077
mkdir -p deploy/nginx/admin-client deploy/nginx/admin-trust
openssl req -x509 -newkey rsa:2048 -nodes -days 30 -subj /CN=JudgeRigid-Local-CA \
  -addext basicConstraints=critical,CA:TRUE -addext keyUsage=critical,keyCertSign,cRLSign \
  -keyout deploy/nginx/admin-client/ca.key -out deploy/nginx/admin-trust/client-ca.pem
openssl req -new -newkey rsa:2048 -nodes -subj /CN=JudgeRigid-Local-Admin \
  -keyout deploy/nginx/admin-client/admin.key -out deploy/nginx/admin-client/admin.csr
printf 'extendedKeyUsage=clientAuth\n' > deploy/nginx/admin-client/admin.ext
openssl x509 -req -in deploy/nginx/admin-client/admin.csr \
  -CA deploy/nginx/admin-trust/client-ca.pem -CAkey deploy/nginx/admin-client/ca.key \
  -CAserial deploy/nginx/admin-client/ca.srl -CAcreateserial -days 30 \
  -extfile deploy/nginx/admin-client/admin.ext -out deploy/nginx/admin-client/admin.pem
openssl pkcs12 -export -inkey deploy/nginx/admin-client/admin.key \
  -in deploy/nginx/admin-client/admin.pem -out deploy/nginx/admin-client/admin.p12
```

Импортируйте `admin.p12` в браузер. На Debian пакет `apache2-utils` предоставляет `htpasswd`. Команда запросит пароль администратора и вернёт bcrypt-хеш. Введите пароль длиной от 12 до 72 байт. Укажите контролируемый вами почтовый адрес.

```sh
admin_email=admin@example.org
hash=$(htpasswd -nBC 12 JudgeAdmin | cut -d : -f 2-)
fingerprint=$(openssl x509 -in deploy/nginx/admin-client/admin.pem -outform DER | openssl dgst -sha256 -r | cut -d ' ' -f 1)
docker compose exec -T postgres psql -X -v ON_ERROR_STOP=1 -U judge_admin -d judgerigid \
  -v "admin_email=$admin_email" -v "hash=$hash" -v "fingerprint=$fingerprint" <<'SQL'
BEGIN;
INSERT INTO users (username, email, password_hash, role, email_verified_at)
VALUES ('JudgeAdmin', :'admin_email', :'hash', 'admin', now())
RETURNING id AS user_id \gset
INSERT INTO staff_certificates (fingerprint, user_id) VALUES (decode(:'fingerprint', 'hex'), :user_id);
COMMIT;
SQL
unset hash
docker compose --profile web --profile admin --profile observability up -d --build
```

Войдите на `https://localhost:9443/admin`, создайте первую учебную группу и назначьте себя проверяющим. После регистрации проверяющего назначьте его на группу и привяжите его клиентский сертификат. Ученик выбирает курс и группу при регистрации. У администратора остаётся доступ к журналам всех групп.
