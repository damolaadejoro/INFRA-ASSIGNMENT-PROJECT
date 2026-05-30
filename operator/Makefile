# ============================================================
# Makefile — Common developer tasks for the ConfigMirror Operator
# ============================================================

# Variables — override via env or CLI: make docker-build IMG=my-repo/image:tag
OPERATOR_NAME  ?= configmirror-operator
IMG            ?= configmirror-operator:latest
NAMESPACE      ?= ops
CRD_OPTIONS    ?= "crd:trivialVersions=true,preserveUnknownFields=false"

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

.PHONY: all build run test lint docker-build docker-push install uninstall deploy undeploy help

all: build

# -------------------------------------------------------
# Build
# -------------------------------------------------------
build: fmt vet   ## Compile the operator binary
	go build -o bin/manager main.go

run: fmt vet     ## Run the operator locally against the current kubeconfig cluster
	go run ./main.go --leader-elect=false --disable-db=false

run-no-db: fmt vet  ## Run without RDS (useful for local testing)
	go run ./main.go --leader-elect=false --disable-db=true

# -------------------------------------------------------
# Code quality
# -------------------------------------------------------
fmt:             ## Run go fmt
	go fmt ./...

vet:             ## Run go vet
	go vet ./...

lint:            ## Run golangci-lint (install: brew install golangci-lint)
	golangci-lint run ./...

test:            ## Run unit tests
	go test ./... -v -count=1

test-cover:      ## Run tests with coverage report
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# -------------------------------------------------------
# Docker
# -------------------------------------------------------
docker-build:    ## Build the Docker image
	docker build -t $(IMG) .

docker-push:     ## Push the Docker image
	docker push $(IMG)

docker-build-push: docker-build docker-push  ## Build and push in one step

# -------------------------------------------------------
# Kubernetes — CRD & RBAC
# -------------------------------------------------------
install:         ## Install CRD into the cluster
	kubectl apply -f config/crd/configmirror.yaml
	kubectl apply -f config/rbac/role.yaml

uninstall:       ## Remove CRD from the cluster
	kubectl delete -f config/crd/configmirror.yaml --ignore-not-found

# -------------------------------------------------------
# Sample resources for testing
# -------------------------------------------------------
create-namespaces:   ## Create test namespaces
	kubectl create namespace ops --dry-run=client -o yaml | kubectl apply -f -
	kubectl create namespace app-source --dry-run=client -o yaml | kubectl apply -f -
	kubectl create namespace app-staging --dry-run=client -o yaml | kubectl apply -f -
	kubectl create namespace app-prod --dry-run=client -o yaml | kubectl apply -f -

apply-sample:    ## Apply the sample ConfigMirror CR and test ConfigMap
	kubectl apply -f config/samples/configmirror_sample.yaml

delete-sample:   ## Delete the sample resources
	kubectl delete -f config/samples/configmirror_sample.yaml --ignore-not-found

# -------------------------------------------------------
# Observability
# -------------------------------------------------------
status:          ## Check ConfigMirror status
	kubectl get configmirrors -A
	@echo ""
	kubectl describe configmirrors -n $(NAMESPACE)

logs:            ## Tail operator logs
	kubectl logs -n $(NAMESPACE) -l app=$(OPERATOR_NAME) --follow

# -------------------------------------------------------
# Full local dev workflow
# -------------------------------------------------------
dev-setup: install create-namespaces apply-sample  ## Full setup for local dev
	@echo "Dev environment ready. Run 'make run-no-db' to start the operator."

help:            ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'