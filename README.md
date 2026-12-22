# ДЗ-3. Основы работы с Kubernetes

Минимальный Go HTTP-сервис, порт 8000, два маршрута `GET /health` и `GET /health/`. Ответ HTTP 200 с JSON `{"status":"OK"}`. БД, Kafka и другие компоненты не требуются.

## Связь с Food Platform

| Требование | Фактура исходного проекта | Учебное решение |
| --- | --- | --- |
| Health | `pkg/httpx/health.go`, `pkg/httpx/httpx_test.go`, `services/gateway/internal/gateway/gateway.go` | Адаптированы оба маршрута, JSON и проверка контракта |
| Порт 8000 | `deploy/values/gateway.yaml` (8080) | 8000 непосредственно в приложении |
| Docker | `deploy/docker/Dockerfile` — многостадийная сборка Go, nonroot | Многостадийный Dockerfile, scratch, UID 65532 |
| Deployment, Service, Ingress | `deploy/charts/service/templates/` | Три самостоятельных YAML в `manifests/` |
| Две реплики | `deploy/values/gateway.yaml` | `replicas: 2` |
| Host | `deploy/charts/service/values.yaml` — `arch.homework`, класс nginx | Те же host и класс |
| Docker Hub | `food/gateway:dev` — локальное имя, публикация не подтверждена | Отдельный учебный образ `docker.io/gripiniak/homework03-health:v1` |
| Probes | liveness `/health/`, readiness `/actuator/health` | Обе пробы `/health/`, внешних зависимостей нет |

Gateway исходного проекта требует JWKS auth для готовности. Выделение health-обработчика позволяет провести тест полностью автономно.

```mermaid
flowchart LR
    C[HTTP client] -->|arch.homework /health| I[NGINX Ingress]
    I --> S[ClusterIP Service :80]
    S --> A[Pod :8000]
    S --> B[Pod :8000]
```

## Сборка и публикация

Из корня учебного проекта. Оба архитектурных варианта обеспечивают совместимость Apple Silicon и amd64.

```bash
go test ./...
docker login --username gripiniak
docker buildx build --platform linux/amd64,linux/arm64 \
  -t docker.io/gripiniak/homework03-health:v1 --push .
```

## Развёртывание

Команды рассчитаны на отдельный учебный кластер с kubeconfig, который не содержит контекст Food Platform. Например, выделенный kind-кластер. Перед выполнением задайте абсолютный путь к его kubeconfig и убедитесь в контексте.

```bash
export KUBECONFIG=/tmp/homework03-kubeconfig
kind create cluster --name homework03 --kubeconfig "$KUBECONFIG"
kubectl config current-context
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm repo update
helm upgrade --install homework-nginx ingress-nginx/ingress-nginx \
  --namespace ingress-nginx --create-namespace --version 4.15.1 \
  --set controller.service.type=ClusterIP --wait
kubectl create namespace homework03
kubectl -n homework03 apply -f manifests/
kubectl -n homework03 rollout status deployment/homework-health --timeout=180s
kubectl -n homework03 get deployment,pods,service,ingress
```

Манифесты можно применить командой `kubectl -n homework03 apply -f .` из `manifests/`. Для учебного задания используется ingress-nginx по требованиям курса. Инструкции: [установка](https://kubernetes.github.io/ingress-nginx/deploy/), [rewrite](https://kubernetes.github.io/ingress-nginx/examples/rewrite/).

Для kind откройте локальный порт отдельным терминалом, используя тот же kubeconfig:

```bash
kubectl -n ingress-nginx port-forward --address 127.0.0.1 svc/homework-nginx-ingress-nginx-controller 18080:80
```

Добавьте `127.0.0.1 arch.homework` в `/etc/hosts` только при отсутствии конфликтующей записи. Альтернатива без изменения hosts — `curl --connect-to arch.homework:80:127.0.0.1:18080 http://arch.homework/health`. Если учебный Ingress доступен на порту 80, используйте URL из задания непосредственно.

```bash
curl http://arch.homework/health
curl http://arch.homework/health/
newman run postman/health.postman_collection.json
# Для port-forward на 18080:
newman run postman/health.postman_collection.json --env-var baseUrl=http://127.0.0.1:18080
```

## Дополнительное задание

```bash
kubectl -n homework03 apply -f optional/ingress-rewrite.yaml
curl http://arch.homework/otusapp/pavel/health
# Для kind с port-forward:
curl --connect-to arch.homework:80:127.0.0.1:18080 http://arch.homework/otusapp/pavel/health
```

Префикс `/otusapp/pavel` удаляется правилом rewrite, группа `$2` передаётся приложению как `/health`. При необходимости замените `pavel` на требуемое имя студента. Для port-forward используйте порт 18080.

## Удаление

Только в отдельном учебном кластере с подтверждённым kubeconfig.

```bash
kubectl -n homework03 delete -f optional/ingress-rewrite.yaml --ignore-not-found
kubectl -n homework03 delete -f manifests/
kubectl delete namespace homework03
helm uninstall homework-nginx -n ingress-nginx
kind delete cluster --name homework03 --kubeconfig "$KUBECONFIG"
```

## Фактические проверки

- `go test ./...` — успешно.
- Локальная сборка Docker для linux/arm64 — успешно, образ `homework03-health:local`.
- Оба запроса к отдельному контейнеру по выделенному localhost-порту 63503 — HTTP 200, ожидаемый JSON.
- Newman 6.2.3 — 2 запроса, 6 проверок, 0 ошибок. Контейнер после теста остановлен и удалён.
- Публикация Docker Hub подтверждена журналом сборки и отправки от 22.12.2026. Обе платформы linux/amd64 и linux/arm64 вошли в опубликованный мультиархитектурный образ. Digest: `sha256:2f2c26611b45a508e4b17d55476da5dcf70cd4ba8a2644cfc104f55311468be0`. [Docker Hub](https://hub.docker.com/r/gripiniak/homework03-health/tags). Проверка маршрутизации в Kubernetes и GitHub PR также выполнены, см. ниже.

- Статическая проверка YAML, селекторов, портов, ссылок Ingress, числа реплик и регулярного выражения rewrite — успешно.
- Git HEAD Food Platform до и после: `17b6e2f4dfd6ac696d82393fde6f2223c605fbc0`; вывод `git status --porcelain=v1 -uall` совпал.

- Сборка linux/amd64 и запуск контейнера через эмуляцию Docker Desktop — успешно, `/health` вернул ожидаемый JSON.

### Проверка Kubernetes (22.12.2026)

- Учебный кластер kind v0.33.0, Kubernetes v1.37.0, контекст `kind-homework03`, namespace `homework03`. NGINX Ingress Controller v1.15.1 установлен через Helm (chart 4.15.1, статус `deployed`).
- Deployment `homework-health` — `2/2` Ready, 2 Available; оба Pod Running, 0 перезапусков. EndpointSlice — два адреса на порту 8000.
- В изолированной среде адрес прокси, унаследованный kind, не был доступен из node-контейнера. Для проверки были импортированы локальные ARM64-слои опубликованного учебного образа и официальных образов контроллера и admission job. Манифест Deployment указывает опубликованный образ Docker Hub. Независимое скачивание образа из Docker Hub внутри Pod не проверялось.
- Из-за исчерпания стандартных пулов Docker создана отдельная bridge-сеть kind с IPv4-подсетью `10.245.76.0/24`. Существующие сети не удалялись.

Фактические запросы через Ingress (локально перенаправлен порт 18080, HTTP Host `arch.homework`):

```text
GET /health                       200 {"status":"OK"}
GET /health/                      200 {"status":"OK"}
GET /otusapp/pavel/health         200 {"status":"OK"}
```

Newman через Ingress: 2 запроса, 6 проверок, 0 ошибок. Host передается из переменной `host` коллекции, поэтому тест доступен без редактирования `/etc/hosts` через `baseUrl=http://127.0.0.1:18080`.

[Pull Request для сдачи](https://github.com/pavelgr1408/homework03-health/pull/1).
