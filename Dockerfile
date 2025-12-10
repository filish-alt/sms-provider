FROM golang:1.24 AS build
ADD app /app
WORKDIR /app
EXPOSE 5000
RUN go mod download
RUN go build -ldflags "-linkmode external -extldflags -static" -o bin/app

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /app/bin /
EXPOSE 5000

# Set default environment variables for SMS provider
ENV AFROMESSAGE_TOKEN=eyJhbGciOiJIUzI1NiJ9.eyJpZGVudGlmaWVyIjoiY1J1bGtMWVlUNHVtTXpvZnRxSHNMbFVvb29leDFxRWYiLCJleHAiOjE4Nzg3MTc4MjAsImlhdCI6MTcyMDk1MTQyMCwianRpIjoiMDcyOTgyNzgtZmE0Ni00YjUyLThjNDQtMTUzZDA4NGNmNjE1In0.S-RoMFAB9UeGVGPmW8H3yj8I-aPlfnGBVHaC9Mo44Do
ENV AFROMESSAGE_FROM=e80ad9d8-adf3-463f-80f4-7c4b39f7f164
ENV AFROMESSAGE_SENDER=Qetero
ENV AFROMESSAGE_BASE_URL=https://api.afromessage.com

ENTRYPOINT ["./app"]