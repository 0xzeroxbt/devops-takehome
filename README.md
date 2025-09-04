# DevOps Take-Home Exercise

This repository contains a multi-service microservices application created for a DevOps role take-home exercise.

## Architecture Overview

The application consists of 4 interconnected services that contains real-time communication, WebSocket connections,
HTTP streaming, and API authentication:

- **[Service-1](./service-1/)** - Web dashboard that displays real-time data from all services
- **[Service-2](./service-2/)** - WebSocket proxy that aggregates data from services 3 & 4 
- **[Service-3](./service-3/)** - HTTP streaming service that generates random numbers
- **[Service-4](./service-4/)** - WebSocket service that broadcasts timestamps

## Getting Started

Each service has its own README with detailed setup and run instructions. Start by setting up the environment
variables and then running the services in the following order:

1. Start Service-3 and Service-4 (they can run independently)
2. Start Service-2 (depends on Service-3 and Service-4)
3. Open Service-1 in a web browser to view the dashboard

## Task Details

Your objective is to implement a complete DevOps pipeline and infrastructure for deploying this multi-service application to AWS. This task evaluates your skills in containerization, CI/CD, infrastructure as code, service orchestration, and monitoring.

### Requirements

#### 1. Repository Management
- **Option A**: Create 4 separate GitHub repositories (one per service)
- **Option B**: Create a single monorepo containing all services
- All repositories must be hosted on GitHub (public, private, or organization - all acceptable)
- For private repos or GitHub organizations, invite this GitHub user for access: `0xzeroxbt`
- All CI/CD pipelines must start with **GitHub Actions** (can integrate with external services like Jenkins, AWS CodePipeline, etc.)

#### 2. Containerization
- Create a `Dockerfile` for each service (services 1-4)
- Ensure containers are production-ready and optimized
- Handle environment variables and configuration properly

#### 3. Container Registry
- Push all Docker images to **Amazon ECR**
- Implement proper image tagging strategy
- Set up automated image builds and pushes via GitHub Actions

#### 4. Container Orchestration
- Deploy all services to a single **AWS ECS cluster**
- Create at least 4 ECS services (one for each application service)
- Configure proper resource allocation (CPU, memory)
- Implement health checks for all services (health check endpoints provided)
- Use only EC2 launch type (no Fargate)

#### 5. Continuous Deployment
- Set up automated deployment pipeline
- Each Git push/merge should trigger deployment of new Docker image version
- ECS services should automatically update with new image versions
- Implement proper deployment strategies

#### 6. Network Security
- **All services must NOT be directly accessible from public internet**
- Services should only be accessible within the VPC
- Implement proper security groups and network ACLs
- Use private subnets for application services

#### 7. API Gateway & Load Balancer
- Deploy **Nginx** service as API gateway/reverse proxy
- Nginx should be the only publicly accessible entry point
- This should be a separate ECS service (i.e., Service-5)
- Configure Nginx to route traffic to:
  - Service-1 (web dashboard)
  - Service-2 (WebSocket proxy)
- Implement proper SSL/TLS termination (bonus points, AWS Certificate Manager acceptable)

#### 8. Service Discovery
- Implement proper service discovery mechanism
- Service-2 must connect to Service-3 and Service-4 using service discovery addresses
- Update Service-2 configuration to use dynamic service discovery instead of hardcoded addresses (hint: environment variables)
- Ensure new services are automatically discoverable

#### 9. High Availability & Reliability
- Configure services for high uptime
- Implement proper health checks and monitoring
- Set up auto-scaling policies where appropriate
- Configure proper restart policies
- Implement graceful shutdowns

#### 10. Logging & Monitoring
- Capture and centralize stdout/stderr logs from all services
- **AWS CloudWatch** is acceptable
- Implement log aggregation and searchability
- Set up basic alerting for service failures

#### 11. Version Management & Rollback
- Implement deployment versioning using **Git commit hashes**
- Provide mechanism to rollback to previous versions by specifying Git commit hash
- Document the rollback process
- Ensure rollback capability works across all services

### Bonus Requirements (Optional)
Implement additional observability tools and practices:
- Distributed tracing (e.g., AWS X-Ray, Jaeger)
- Application metrics and dashboards (e.g., Prometheus + Grafana)
- Infrastructure monitoring (e.g., CloudWatch Insights, custom metrics)
- Secrets management (e.g., AWS Secrets Manager, Parameter Store)

### Deliverables

1. **GitHub Repository/Repositories** with complete source code
2. **Documentation** explaining:
   - Architecture decisions and trade-offs
   - Deployment process and pipeline
   - How to run/deploy the application
   - Rollback procedures
   - Monitoring and troubleshooting guides
3. **CI/CD Pipeline** demonstrating automated deployments
4. Terraform/CloudFormation scripts for infrastructure provisioning
5. (Optional) **Live Demo Environment** running on AWS

### Evaluation Criteria

- **Functionality**: All services work correctly in the deployed environment
- **Architecture**: Well-designed, scalable, and maintainable infrastructure
- **Security**: Proper network isolation and security best practices
- **Automation**: Complete CI/CD pipeline with minimal manual intervention
- **Documentation**: Clear, comprehensive documentation
- **Observability**: Effective monitoring and logging implementation
- **Code Quality**: Clean, well-structured code and configurations

### Important Notes

- Consider the interdependencies between services when designing the deployment order
- Ensure all environment variables are properly configured in the ECS environment
- Test the complete workflow including rollbacks before final submission

Good luck! Feel free to reach out if you need clarification on any requirements.
