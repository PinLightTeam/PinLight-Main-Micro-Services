# Сборка и деплой сервисов RealTimeMap.
#
# Прод (2 ядра / 4 ГБ) образы не собирает — только тянет из GHCR.
# Сборка идёт в GitHub Actions либо локально на машине разработчика.

SERVICES := mark-service comment-service feedback-service gamification-service smtp-service social-service notification-service admin-service
REGISTRY := ghcr.io
OWNER    := realtimemap
TAG      ?= latest

# Ограничители нагрузки для слабых машин (см. build/Dockerfile)
JOBS ?=
PROCS ?=
BUILD_ARGS := $(if $(JOBS),--build-arg BUILD_JOBS=$(JOBS)) $(if $(PROCS),--build-arg GOMAXPROCS=$(PROCS))

.PHONY: help pull up down deploy logs ps build build-one push-one swarm-networks stack-config stack-deploy stack-ps

help:
	@echo "Прод:"
	@echo "  make deploy            — pull свежих образов + перезапуск"
	@echo "  make pull / up / down  — по отдельности"
	@echo "  make ps / logs         — состояние и логи"
	@echo ""
	@echo "Swarm:"
	@echo "  make swarm-networks    — один раз: overlay-сети"
	@echo "  make stack-deploy      — выкатить стек (нужен DATA_VOLUME_PREFIX в .env)"
	@echo "  make stack-config      — проверить итоговый стек без выкатки"
	@echo "  make stack-ps          — состояние сервисов стека"
	@echo ""
	@echo "Локальная сборка (не на проде):"
	@echo "  make build                       — все сервисы"
	@echo "  make build-one S=mark-service    — один сервис"
	@echo "  make push-one  S=mark-service    — собрать и запушить в GHCR"
	@echo ""
	@echo "Щадящий режим на слабой машине:"
	@echo "  make build-one S=mark-service JOBS=1 PROCS=1"

# ---------- прод ----------

pull:
	docker compose pull

up:
	docker compose up -d

down:
	docker compose down

deploy: pull up
	@echo "Готово. Состояние:"
	@docker compose ps

ps:
	docker compose ps

logs:
	docker compose logs -f --tail=100

# ---------- swarm ----------

STACK ?= rtm
STACK_FILES := -f docker-compose.yml -f docker-compose.swarm.yml

# Хэши файлов попадают в имена секретов (см. docker-compose.swarm.yml)
define STACK_ENV
rev() { sha256sum "$$1" | cut -c1-12; }; \
for s in $(SERVICES); do \
	n=$$(echo $${s%-service} | tr a-z A-Z); \
	export "$${n}_CONFIG_REV=$$(rev services/$$s/config/config.yaml)"; \
done; \
export NOTIFICATION_FCM_REV=$$(rev services/notification-service/config/serviceAccountKey.json);
endef

# stack deploy не принимает поле name и порты-строки из вывода compose config
STACK_RENDER = docker compose -p $(STACK) $(STACK_FILES) config | \
	sed -E -e '/^name:/d' -e 's/^( +published: )"([0-9]+)"/\1\2/'

# attachable — чтобы контейнеры вне стека (auth-backend, kafka) остались в тех же сетях
swarm-networks:
	@for n in web service-network kafka-network; do \
		scope=$$(docker network inspect -f '{{.Scope}}' $$n 2>/dev/null); \
		if [ -z "$$scope" ]; then \
			docker network create --driver overlay --attachable $$n; \
		elif [ "$$scope" != swarm ]; then \
			echo "сеть $$n имеет scope=$$scope, нужна overlay: отключите контейнеры и удалите её (docker network rm $$n)"; \
			exit 1; \
		fi; \
	done

stack-config:
	@$(STACK_ENV) $(STACK_RENDER) | docker stack config -c - >/dev/null && echo "Стек корректен"

stack-deploy:
	@$(STACK_ENV) $(STACK_RENDER) | docker stack deploy --with-registry-auth -c - $(STACK)

stack-ps:
	docker stack services $(STACK)

# ---------- локальная сборка ----------

build:
	@for s in $(SERVICES); do \
		echo "=== $$s ==="; \
		docker build $(BUILD_ARGS) --build-arg SERVICE=$$s \
			-f build/Dockerfile -t $(REGISTRY)/$(OWNER)/$$s:$(TAG) . || exit 1; \
	done

build-one:
	@test -n "$(S)" || { echo "Укажи сервис: make build-one S=mark-service"; exit 1; }
	docker build $(BUILD_ARGS) --build-arg SERVICE=$(S) \
		-f build/Dockerfile -t $(REGISTRY)/$(OWNER)/$(S):$(TAG) .

push-one: build-one
	docker push $(REGISTRY)/$(OWNER)/$(S):$(TAG)
