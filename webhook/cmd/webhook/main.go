package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/yaml"

	"github.com/steeling/azure-otel/webhook/pkg/config"
	"github.com/steeling/azure-otel/webhook/pkg/types"
)

var (
	port       = flag.Int("port", 8443, "Webhook server port")
	certFile   = flag.String("cert-file", "/etc/webhook/certs/tls.crt", "TLS certificate file")
	keyFile    = flag.String("key-file", "/etc/webhook/certs/tls.key", "TLS key file")
	healthPort = flag.Int("health-port", 8080, "Health check port")
)

type WebhookServer struct {
	generator *config.Generator
	clientset *kubernetes.Clientset
}

func main() {
	flag.Parse()

	log.Println("Starting Azure OTel Configuration Webhook...")

	// Create Kubernetes client
	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		log.Fatalf("Failed to get in-cluster config: %v", err)
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		log.Fatalf("Failed to create clientset: %v", err)
	}

	// Create webhook server
	server := &WebhookServer{
		generator: config.NewGenerator(),
		clientset: clientset,
	}

	// Start health check server
	go server.startHealthServer()

	// Start webhook server
	mux := http.NewServeMux()
	mux.HandleFunc("/validate", server.handleValidate)
	mux.HandleFunc("/mutate", server.handleMutate)

	httpServer := &http.Server{
		Addr:      fmt.Sprintf(":%d", *port),
		Handler:   mux,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	// Setup graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Webhook server listening on port %d", *port)
		if err := httpServer.ListenAndServeTLS(*certFile, *keyFile); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start webhook server: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down webhook server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("Failed to shutdown server: %v", err)
	}

	log.Println("Server stopped")
}

func (s *WebhookServer) startHealthServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	log.Printf("Health check server listening on port %d", *healthPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", *healthPort), mux); err != nil {
		log.Fatalf("Failed to start health server: %v", err)
	}
}

func (s *WebhookServer) handleValidate(w http.ResponseWriter, r *http.Request) {
	log.Println("Received validation request")

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		http.Error(w, "failed to read request", http.StatusBadRequest)
		return
	}

	// Parse admission review
	admissionReview := &admissionv1.AdmissionReview{}
	if err := json.Unmarshal(body, admissionReview); err != nil {
		log.Printf("Failed to parse admission review: %v", err)
		http.Error(w, "failed to parse admission review", http.StatusBadRequest)
		return
	}

	// Process request
	response := s.processValidation(admissionReview.Request)

	// Create response
	admissionReview.Response = response
	admissionReview.Response.UID = admissionReview.Request.UID

	// Write response
	responseBytes, err := json.Marshal(admissionReview)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		http.Error(w, "failed to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(responseBytes)
}

func (s *WebhookServer) handleMutate(w http.ResponseWriter, r *http.Request) {
	log.Println("Received mutation request")

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		http.Error(w, "failed to read request", http.StatusBadRequest)
		return
	}

	// Parse admission review
	admissionReview := &admissionv1.AdmissionReview{}
	if err := json.Unmarshal(body, admissionReview); err != nil {
		log.Printf("Failed to parse admission review: %v", err)
		http.Error(w, "failed to parse admission review", http.StatusBadRequest)
		return
	}

	// Process request
	response := s.processMutation(admissionReview.Request)

	// Create response
	admissionReview.Response = response
	admissionReview.Response.UID = admissionReview.Request.UID

	// Write response
	responseBytes, err := json.Marshal(admissionReview)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		http.Error(w, "failed to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(responseBytes)
}

func (s *WebhookServer) processValidation(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	log.Printf("Validating %s: %s/%s", req.Kind.Kind, req.Namespace, req.Name)

	response := &admissionv1.AdmissionResponse{
		Allowed: true,
	}

	switch req.Kind.Kind {
	case "Collector":
		return s.validateCollector(req)
	case "ScrapeConfig":
		return s.validateScrapeConfig(req)
	case "Storage":
		return s.validateStorage(req)
	default:
		response.Result = &metav1.Status{
			Message: fmt.Sprintf("unsupported kind: %s", req.Kind.Kind),
		}
	}

	return response
}

func (s *WebhookServer) processMutation(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	log.Printf("Mutating %s: %s/%s", req.Kind.Kind, req.Namespace, req.Name)

	response := &admissionv1.AdmissionResponse{
		Allowed: true,
	}

	switch req.Kind.Kind {
	case "Collector":
		return s.mutateCollector(req)
	case "ScrapeConfig":
		return s.mutateScrapeConfig(req)
	default:
		// No mutation needed
	}

	return response
}

func (s *WebhookServer) validateCollector(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	collector := &types.Collector{}
	if err := yaml.Unmarshal(req.Object.Raw, collector); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to parse Collector: %v", err),
			},
		}
	}

	// Validate mode
	validModes := map[string]bool{
		"daemonset":   true,
		"statefulset": true,
		"both":        true,
		"deployment":  true,
	}

	if !validModes[collector.Spec.Mode] {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("invalid mode: %s (must be daemonset, statefulset, both, or deployment)", collector.Spec.Mode),
			},
		}
	}

	// Validate exporters
	if len(collector.Spec.Exporters) == 0 && len(collector.Spec.StorageRefs) == 0 && collector.Spec.RawAlloyConfig == "" {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: "must specify at least one exporter, storageRef, or rawAlloyConfig",
			},
		}
	}

	return &admissionv1.AdmissionResponse{
		Allowed: true,
	}
}

func (s *WebhookServer) validateScrapeConfig(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	scrapeConfig := &types.ScrapeConfig{}
	if err := yaml.Unmarshal(req.Object.Raw, scrapeConfig); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to parse ScrapeConfig: %v", err),
			},
		}
	}

	// Validate collectorRef
	if scrapeConfig.Spec.CollectorRef.Name == "" {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: "collectorRef.name is required",
			},
		}
	}

	// Validate type
	validTypes := map[string]bool{
		"metrics":  true,
		"logs":     true,
		"traces":   true,
		"profiles": true,
	}

	if !validTypes[scrapeConfig.Spec.Type] {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("invalid type: %s (must be metrics, logs, traces, or profiles)", scrapeConfig.Spec.Type),
			},
		}
	}

	return &admissionv1.AdmissionResponse{
		Allowed: true,
	}
}

func (s *WebhookServer) validateStorage(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	storage := &types.Storage{}
	if err := yaml.Unmarshal(req.Object.Raw, storage); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to parse Storage: %v", err),
			},
		}
	}

	// Validate type
	validTypes := map[string]bool{
		"clickhouse":   true,
		"prometheus":   true,
		"tempo":        true,
		"loki":         true,
		"azuremonitor": true,
	}

	if !validTypes[storage.Spec.Type] {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("invalid type: %s", storage.Spec.Type),
			},
		}
	}

	return &admissionv1.AdmissionResponse{
		Allowed: true,
	}
}

func (s *WebhookServer) mutateCollector(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	collector := &types.Collector{}
	if err := yaml.Unmarshal(req.Object.Raw, collector); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to parse Collector: %v", err),
			},
		}
	}

	// Generate Alloy configuration
	alloyConfig, err := s.generator.GenerateCollectorConfig(collector)
	if err != nil {
		log.Printf("Failed to generate config: %v", err)
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to generate Alloy config: %v", err),
			},
		}
	}

	// Create ConfigMap
	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-config", collector.Name),
			Namespace: collector.Namespace,
			Labels: map[string]string{
				"app":                          collector.Name,
				"monitoring.azure.com/managed": "true",
			},
		},
		Data: map[string]string{
			"config.alloy": alloyConfig,
		},
	}

	// Create or update ConfigMap
	ctx := context.Background()
	existingCM, err := s.clientset.CoreV1().ConfigMaps(collector.Namespace).Get(ctx, configMap.Name, metav1.GetOptions{})
	if err == nil {
		// Update existing
		existingCM.Data = configMap.Data
		_, err = s.clientset.CoreV1().ConfigMaps(collector.Namespace).Update(ctx, existingCM, metav1.UpdateOptions{})
		if err != nil {
			log.Printf("Failed to update ConfigMap: %v", err)
		} else {
			log.Printf("Updated ConfigMap: %s/%s", collector.Namespace, configMap.Name)
		}
	} else {
		// Create new
		_, err = s.clientset.CoreV1().ConfigMaps(collector.Namespace).Create(ctx, configMap, metav1.CreateOptions{})
		if err != nil {
			log.Printf("Failed to create ConfigMap: %v", err)
		} else {
			log.Printf("Created ConfigMap: %s/%s", collector.Namespace, configMap.Name)
		}
	}

	return &admissionv1.AdmissionResponse{
		Allowed: true,
	}
}

func (s *WebhookServer) mutateScrapeConfig(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	scrapeConfig := &types.ScrapeConfig{}
	if err := yaml.Unmarshal(req.Object.Raw, scrapeConfig); err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to parse ScrapeConfig: %v", err),
			},
		}
	}

	// Get the Collector's ConfigMap
	configMapName := fmt.Sprintf("%s-config", scrapeConfig.Spec.CollectorRef.Name)
	ctx := context.Background()

	configMap, err := s.clientset.CoreV1().ConfigMaps(scrapeConfig.Namespace).Get(ctx, configMapName, metav1.GetOptions{})
	if err != nil {
		log.Printf("Failed to get ConfigMap: %v", err)
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("Collector ConfigMap not found: %s", configMapName),
			},
		}
	}

	// Get existing config
	existingConfig := configMap.Data["config.alloy"]

	// Append ScrapeConfig
	newConfig, err := s.generator.AppendScrapeConfig(existingConfig, scrapeConfig)
	if err != nil {
		log.Printf("Failed to append scrape config: %v", err)
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: fmt.Sprintf("failed to append scrape config: %v", err),
			},
		}
	}

	// Update ConfigMap
	configMap.Data["config.alloy"] = newConfig
	_, err = s.clientset.CoreV1().ConfigMaps(scrapeConfig.Namespace).Update(ctx, configMap, metav1.UpdateOptions{})
	if err != nil {
		log.Printf("Failed to update ConfigMap: %v", err)
	} else {
		log.Printf("Updated ConfigMap with ScrapeConfig: %s", scrapeConfig.Name)
	}

	return &admissionv1.AdmissionResponse{
		Allowed: true,
	}
}
