FROM ubuntu:22.04

RUN apt-get update && apt-get install -y python3 python3-pip curl tar openjdk-17-jdk golang git

WORKDIR /app

COPY requirements.txt .
RUN pip3 install --user -r requirements.txt

COPY moderate_app.py .
COPY logs/ ./logs/

ENV API_KEY=changeme

CMD []
