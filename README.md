# Docker admission-controller 

Прокси который слушает на порту 2375, перенаправляет на сокет /var/run/docker.sock или tcp 2376(https),
В зависимости от настройки. 

Поддерживается работа с tls-сертификатами,
для этого нужно указать пути к корневому сетификату, сертификату и ключу клиента.

Основная работа происходит с запросами `/containers/create`, потому как именно там задается конфигурация контейнера.

## Реализованы следующие политики:
#### Безопасность
1. DenyPrivileged         - запрет на запуск привилегированных контейнеров     
2. ForbiddenCapabilities  - Запрещенные linux capabilities
   3. RequireCapDrop      - Сброс capabilities       
4. ForbiddenBindMounts    - Запрещенные монтирования(`/var/run/docker.sock`, `/etc`, `/proc`, `/sys`)
5. ForceReadOnly          - Read only fs   
##### Ресурсы
7. ResourceLimits
8. ForbidUlimitsOverride
10. ForbiddenNetworks 
11. AllowHostPid      
12. ForbiddenPorts    
13. AllowedPortRanges
#### Образы
15. AllowedImages        - Разрешенные образы(белый список), все образы, если пусто.
16. ForbidLatestTag      - Запрет на тег latest
17. AllowedRegistries    - Разрешенные registries

Конфигурация  политик находится в файле `config/policy.yml`, Конфигурация самого приложения - в `config/config.yml`. 

## Запуск
   Для запуска нужно записать в переменную среды CONFIG_PATH путь до файла с конфигурацией.
   Также нужно указать в DOCKER_HOST адрес на котором слушает приложение, 
   через переменную среды или через флаг docker cli.
   Сборка через Makefile