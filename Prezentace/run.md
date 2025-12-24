/home/zakk/School/M3SEM/FA/prezentace/velociraptor-docker

sudo docker compose build --no-cache && sudo docker compose up

cd /home/zakk/School/M3SEM/FA/prezentace/velociraptor-docker/client

sudo docker cp velociraptor:/velociraptor/clients/linux/velociraptor_client_repacked ./velociraptor_client && sudo chmod +x velociraptor_client && sudo ./velociraptor_client client -v

