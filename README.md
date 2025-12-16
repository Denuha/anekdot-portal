# anekdot-portal


Build docker image

`docker build . -t anekdot-portal`

Run docker container

`docker run -p 1338:1338 --env-file ./.env anekdot-portal`

`docker-compose --env-file .env up`