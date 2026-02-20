
# eq-parsing-service

Сервис для парсинга .tsv, составления отчетов. Имеется единственный REST endpoint с пагинацией для получ. данных по unit_guid.

## Quick Start
- для локального запуска Web-приложения необходимо поднять контейнер с сервисами:
```sh
make dev
```
- накатить миграции:
```sh
make migrate-up
```
- собрать swagger-документацию:
```sh
make docs
```
- запустить приложение:
```sh
make run
```

## API SPEC

Детально с API сервиса можно ознакомиться, обратившись к `swagger-документации`: http://localhost:8081/swagger/index.html#/