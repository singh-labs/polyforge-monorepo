// =============================================================================
// Polyforge CI/CD Pipeline — Primary (Commit-Triggered)
// =============================================================================
// Triggers on every push to main and on pull requests.
// Uses Nx affected detection to build/test only what changed, builds Docker
// images, pushes to GCP Artifact Registry, and deploys to GKE DEV.
// =============================================================================

pipeline {
    agent {
        kubernetes {
            label 'polyforge-ci'
            defaultContainer 'builder'
            yaml """
apiVersion: v1
kind: Pod
metadata:
  labels:
    app: polyforge-ci
spec:
  serviceAccountName: jenkins-ci
  containers:
    - name: builder
      image: golang:1.23-alpine
      command: ['cat']
      tty: true
      resources:
        requests:
          cpu: '1'
          memory: 2Gi
        limits:
          cpu: '2'
          memory: 4Gi
    - name: node
      image: node:20-alpine
      command: ['cat']
      tty: true
      resources:
        requests:
          cpu: '500m'
          memory: 1Gi
    - name: python
      image: python:3.12-slim
      command: ['cat']
      tty: true
      resources:
        requests:
          cpu: '500m'
          memory: 1Gi
    - name: docker
      image: gcr.io/kaniko-project/executor:debug
      command: ['cat']
      tty: true
      volumeMounts:
        - name: docker-config
          mountPath: /kaniko/.docker
    - name: kubectl
      image: bitnami/kubectl:latest
      command: ['cat']
      tty: true
  volumes:
    - name: docker-config
      secret:
        secretName: docker-registry-credentials
"""
        }
    }

    environment {
        GCP_PROJECT    = credentials('gcp-project-id')
        GCP_REGION     = 'us-central1'
        REGISTRY       = "${GCP_REGION}-docker.pkg.dev/${GCP_PROJECT}/polyforge-dev"
        GIT_SHORT_SHA  = sh(script: 'git rev-parse --short=8 HEAD', returnStdout: true).trim()
        CLUSTER_DEV    = 'polyforge-dev'
        CLUSTER_QA     = 'polyforge-qa'
        CLUSTER_PROD   = 'polyforge-prod'

        // Nx configuration
        NX_DAEMON      = 'false'
        NX_VERBOSE_LOGGING = 'false'
    }

    options {
        timeout(time: 30, unit: 'MINUTES')
        disableConcurrentBuilds()
        buildDiscarder(logRotator(numToKeepStr: '20'))
        timestamps()
        ansiColor('xterm')
    }

    stages {
        // =====================================================================
        // Stage 1: Detect Affected Projects
        // =====================================================================
        stage('Detect Changes') {
            steps {
                container('node') {
                    script {
                        sh 'npm ci --prefer-offline --no-audit'

                        def affected = sh(
                            script: 'npx nx show projects --affected --plain 2>/dev/null || echo ""',
                            returnStdout: true
                        ).trim()

                        env.AFFECTED_RAW = affected
                        echo "Affected projects: ${affected}"

                        def projects = affected ? affected.split('\n').collect { it.trim() }.findAll { it } : []

                        // ---------------------------------------------------------
                        // Service detection
                        // ---------------------------------------------------------
                        env.BUILD_CONTROL_PLANE  = projects.contains('control-plane')  ? 'true' : 'false'
                        env.BUILD_SCHEDULER      = projects.contains('scheduler')      ? 'true' : 'false'
                        env.BUILD_AGENT          = projects.contains('agent')           ? 'true' : 'false'
                        env.BUILD_WEB_APP        = projects.contains('web-app')         ? 'true' : 'false'
                        env.BUILD_ML_MODELS      = projects.contains('ml-models')       ? 'true' : 'false'
                        env.BUILD_API_AUTOMATION = projects.contains('api-automation')  ? 'true' : 'false'
                        env.BUILD_UI_AUTOMATION  = projects.contains('ui-automation')   ? 'true' : 'false'
                        env.BUILD_LOGMON         = projects.contains('logmon')          ? 'true' : 'false'
                        env.BUILD_DBUTILS        = projects.contains('dbutils')         ? 'true' : 'false'

                        // ---------------------------------------------------------
                        // Shared-lib dependency propagation:
                        // When logmon or dbutils change, all Go services that depend
                        // on them must also rebuild. Nx handles this via
                        // implicitDependencies, but we enforce it here for clarity.
                        // ---------------------------------------------------------
                        def sharedLibChanged = (env.BUILD_LOGMON == 'true' || env.BUILD_DBUTILS == 'true')

                        if (sharedLibChanged) {
                            echo "Shared Go library changed — marking dependent Go services for rebuild"
                            env.BUILD_CONTROL_PLANE = 'true'
                            env.BUILD_SCHEDULER     = 'true'
                            env.BUILD_AGENT         = 'true'
                        }

                        // Aggregate language flags for stage gating
                        env.HAS_GO_CHANGES = (
                            env.BUILD_CONTROL_PLANE == 'true' ||
                            env.BUILD_SCHEDULER     == 'true' ||
                            env.BUILD_AGENT         == 'true' ||
                            env.BUILD_LOGMON        == 'true' ||
                            env.BUILD_DBUTILS       == 'true'
                        ) ? 'true' : 'false'

                        env.HAS_TS_CHANGES = (
                            env.BUILD_WEB_APP        == 'true' ||
                            env.BUILD_UI_AUTOMATION  == 'true'
                        ) ? 'true' : 'false'

                        env.HAS_PY_CHANGES = (
                            env.BUILD_ML_MODELS      == 'true' ||
                            env.BUILD_API_AUTOMATION == 'true'
                        ) ? 'true' : 'false'
                    }
                }
            }
        }

        // =====================================================================
        // Stage 2: Parallel Build & Test by Language
        // =====================================================================
        stage('Build & Test') {
            parallel {
                // ----- Go -----
                stage('Go Services') {
                    when { expression { env.HAS_GO_CHANGES == 'true' } }
                    stages {
                        stage('Go Lint') {
                            steps {
                                container('builder') {
                                    sh 'go vet ./...'
                                }
                            }
                        }
                        stage('Go Test') {
                            steps {
                                container('builder') {
                                    sh 'go test -race -coverprofile=coverage-go.out -count=1 ./...'
                                }
                            }
                            post {
                                always {
                                    archiveArtifacts artifacts: 'coverage-go.out', allowEmptyArchive: true
                                }
                            }
                        }
                        stage('Go Build') {
                            steps {
                                container('builder') {
                                    sh 'npx nx run-many -t build --projects=control-plane,scheduler,agent --parallel=3'
                                }
                            }
                        }
                    }
                }

                // ----- TypeScript -----
                stage('TypeScript Services') {
                    when { expression { env.HAS_TS_CHANGES == 'true' } }
                    stages {
                        stage('TS Lint') {
                            steps {
                                container('node') {
                                    sh 'npx nx run-many -t lint --projects=web-app,ui-automation --parallel=2'
                                }
                            }
                        }
                        stage('TS Test') {
                            steps {
                                container('node') {
                                    sh 'npx nx run-many -t test --projects=web-app,ui-automation --parallel=2'
                                }
                            }
                        }
                        stage('TS Build') {
                            steps {
                                container('node') {
                                    sh 'npx nx run-many -t build --projects=web-app,ui-automation --parallel=2'
                                }
                            }
                        }
                    }
                }

                // ----- Python -----
                stage('Python Services') {
                    when { expression { env.HAS_PY_CHANGES == 'true' } }
                    stages {
                        stage('Python Lint') {
                            steps {
                                container('python') {
                                    sh '''
                                        pip install --quiet ruff
                                        npx nx run-many -t lint --projects=ml-models,api-automation --parallel=2
                                    '''
                                }
                            }
                        }
                        stage('Python Test') {
                            steps {
                                container('python') {
                                    sh 'npx nx run-many -t test --projects=ml-models,api-automation --parallel=2'
                                }
                            }
                        }
                        stage('Python Build') {
                            steps {
                                container('python') {
                                    sh 'npx nx run-many -t build --projects=ml-models,api-automation --parallel=2'
                                }
                            }
                        }
                    }
                }
            }
        }

        // =====================================================================
        // Stage 3: Docker Build & Push (Kaniko — no Docker daemon needed)
        // =====================================================================
        stage('Docker Build & Push') {
            when {
                allOf {
                    branch 'main'
                    expression {
                        return env.BUILD_CONTROL_PLANE == 'true' ||
                               env.BUILD_SCHEDULER     == 'true' ||
                               env.BUILD_AGENT         == 'true' ||
                               env.BUILD_WEB_APP       == 'true' ||
                               env.BUILD_ML_MODELS     == 'true'
                    }
                }
            }
            parallel {
                stage('Docker: control-plane') {
                    when { expression { env.BUILD_CONTROL_PLANE == 'true' } }
                    steps {
                        container('docker') {
                            sh """
                                /kaniko/executor \
                                    --context=\${WORKSPACE} \
                                    --dockerfile=services/control-plane/Dockerfile \
                                    --destination=${REGISTRY}/control-plane:v\${BUILD_NUMBER}-${GIT_SHORT_SHA} \
                                    --destination=${REGISTRY}/control-plane:latest \
                                    --cache=true \
                                    --cache-repo=${REGISTRY}/control-plane/cache
                            """
                        }
                    }
                }

                stage('Docker: scheduler') {
                    when { expression { env.BUILD_SCHEDULER == 'true' } }
                    steps {
                        container('docker') {
                            sh """
                                /kaniko/executor \
                                    --context=\${WORKSPACE} \
                                    --dockerfile=services/scheduler/Dockerfile \
                                    --destination=${REGISTRY}/scheduler:v\${BUILD_NUMBER}-${GIT_SHORT_SHA} \
                                    --destination=${REGISTRY}/scheduler:latest \
                                    --cache=true \
                                    --cache-repo=${REGISTRY}/scheduler/cache
                            """
                        }
                    }
                }

                stage('Docker: agent') {
                    when { expression { env.BUILD_AGENT == 'true' } }
                    steps {
                        container('docker') {
                            sh """
                                /kaniko/executor \
                                    --context=\${WORKSPACE} \
                                    --dockerfile=services/agent/Dockerfile \
                                    --destination=${REGISTRY}/agent:v\${BUILD_NUMBER}-${GIT_SHORT_SHA} \
                                    --destination=${REGISTRY}/agent:latest \
                                    --cache=true \
                                    --cache-repo=${REGISTRY}/agent/cache
                            """
                        }
                    }
                }

                stage('Docker: web-app') {
                    when { expression { env.BUILD_WEB_APP == 'true' } }
                    steps {
                        container('docker') {
                            sh """
                                /kaniko/executor \
                                    --context=\${WORKSPACE} \
                                    --dockerfile=services/web-app/Dockerfile \
                                    --destination=${REGISTRY}/web-app:v\${BUILD_NUMBER}-${GIT_SHORT_SHA} \
                                    --destination=${REGISTRY}/web-app:latest \
                                    --cache=true \
                                    --cache-repo=${REGISTRY}/web-app/cache
                            """
                        }
                    }
                }

                stage('Docker: ml-models') {
                    when { expression { env.BUILD_ML_MODELS == 'true' } }
                    steps {
                        container('docker') {
                            sh """
                                /kaniko/executor \
                                    --context=\${WORKSPACE} \
                                    --dockerfile=services/ml-models/Dockerfile \
                                    --destination=${REGISTRY}/ml-models:v\${BUILD_NUMBER}-${GIT_SHORT_SHA} \
                                    --destination=${REGISTRY}/ml-models:latest \
                                    --cache=true \
                                    --cache-repo=${REGISTRY}/ml-models/cache
                            """
                        }
                    }
                }
            }
        }

        // =====================================================================
        // Stage 4: Deploy to DEV (auto-deploy on main)
        // =====================================================================
        stage('Deploy to DEV') {
            when {
                branch 'main'
            }
            steps {
                container('kubectl') {
                    script {
                        def tag = "v${BUILD_NUMBER}-${GIT_SHORT_SHA}"
                        def services = [
                            [flag: env.BUILD_CONTROL_PLANE, name: 'control-plane'],
                            [flag: env.BUILD_SCHEDULER,     name: 'scheduler'],
                            [flag: env.BUILD_AGENT,         name: 'agent'],
                            [flag: env.BUILD_WEB_APP,       name: 'web-app'],
                            [flag: env.BUILD_ML_MODELS,     name: 'ml-models'],
                        ]

                        sh """
                            gcloud container clusters get-credentials ${CLUSTER_DEV} \
                                --region ${GCP_REGION} \
                                --project ${GCP_PROJECT}
                        """

                        services.each { svc ->
                            if (svc.flag == 'true') {
                                echo "Deploying ${svc.name} to DEV with tag ${tag}"
                                sh """
                                    cd infra/k8s/overlays/dev
                                    kustomize edit set image IMAGE_PLACEHOLDER=${REGISTRY}/${svc.name}:${tag}
                                    kustomize build . | kubectl apply -f - -n polyforge-dev
                                    kubectl rollout status deployment/${svc.name} \
                                        -n polyforge-dev --timeout=180s
                                """
                            }
                        }
                    }
                }
            }
        }
    }

    // =========================================================================
    // Post Actions
    // =========================================================================
    post {
        success {
            echo "Pipeline completed successfully for commit ${GIT_SHORT_SHA}"
        }
        failure {
            echo "Pipeline FAILED for commit ${GIT_SHORT_SHA}"
            // Uncomment below to enable Slack notifications:
            // slackSend(
            //     channel: '#polyforge-ci',
            //     color: 'danger',
            //     message: "❌ Build failed: ${env.JOB_NAME} #${env.BUILD_NUMBER}\n${env.BUILD_URL}"
            // )
        }
        always {
            // Clean up workspace to free agent disk space
            cleanWs(
                deleteDirs: true,
                disableDeferredWipeout: true,
                patterns: [
                    [pattern: 'node_modules/**', type: 'EXCLUDE'],
                    [pattern: '.nx/cache/**',    type: 'EXCLUDE']
                ]
            )
        }
    }
}
