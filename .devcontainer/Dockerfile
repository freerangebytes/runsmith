FROM golang:1.26

COPY --from=alpine/helm:4 /usr/bin/helm /usr/local/bin/helm

RUN curl -L -o kubebuilder "https://go.kubebuilder.io/dl/latest/$(go env GOOS)/$(go env GOARCH)" && \
    chmod +x kubebuilder && mv kubebuilder /usr/local/bin/
