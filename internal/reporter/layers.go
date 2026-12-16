package reporter

import (
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/Anubisx404/Extent/internal/evidence"
	"github.com/Anubisx404/Extent/internal/frontend"
	"github.com/Anubisx404/Extent/internal/journey"
	"github.com/Anubisx404/Extent/internal/network"
)

type LayerMetrics struct {
	Infrastructure     *InfraLayer          `json:"infrastructure,omitempty"`
	NetworkEdge        *network.Result      `json:"networkEdge,omitempty"`
	DatabaseStorage    *DatabaseLayer       `json:"databaseStorage,omitempty"`
	CacheMessaging     *CacheMessagingLayer `json:"cacheMessaging,omitempty"`
	ApplicationRuntime *RuntimeLayer        `json:"applicationRuntime,omitempty"`
	APIEndpoint        *APILayer            `json:"apiEndpoint,omitempty"`
	Frontend           *frontend.Result     `json:"frontend,omitempty"`
	EndToEnd           *EndToEndLayer       `json:"endToEnd,omitempty"`
}

type InfraLayer struct {
	Status              string  `json:"status"`
	CPUUtilizationPct   float64 `json:"cpuUtilizationPct,omitempty"`
	CPUStealPct         float64 `json:"cpuStealPct,omitempty"`
	LoadAvg1m           float64 `json:"loadAvg1m,omitempty"`
	LoadAvg5m           float64 `json:"loadAvg5m,omitempty"`
	ContextSwitchesSec  float64 `json:"contextSwitchesSec,omitempty"`
	RSSBytes            float64 `json:"rssBytes,omitempty"`
	PageCacheBytes      float64 `json:"pageCacheBytes,omitempty"`
	SwapActivitySec     float64 `json:"swapActivitySec,omitempty"`
	OOMKills            float64 `json:"oomKills,omitempty"`
	DiskIOPS            float64 `json:"diskIops,omitempty"`
	DiskThroughputMBs   float64 `json:"diskThroughputMbs,omitempty"`
	IOWaitPct           float64 `json:"ioWaitPct,omitempty"`
	ContainerCPUCores   float64 `json:"containerCpuCores,omitempty"`
	ContainerCPUUtilPct float64 `json:"containerCpuUtilPct,omitempty"`
	CPUThrottleRatio    float64 `json:"cpuThrottleRatio,omitempty"`
}

type DatabaseLayer struct {
	Status                string  `json:"status"`
	QueryP50MS            float64 `json:"queryP50Ms,omitempty"`
	QueryP95MS            float64 `json:"queryP95Ms,omitempty"`
	QueryP99MS            float64 `json:"queryP99Ms,omitempty"`
	PlanTimeMS            float64 `json:"planTimeMs,omitempty"`
	ExecTimeMS            float64 `json:"execTimeMs,omitempty"`
	BufferHitRatio        float64 `json:"bufferHitRatio,omitempty"`
	LockWaits             float64 `json:"lockWaits,omitempty"`
	DeadlocksSec          float64 `json:"deadlocksSec,omitempty"`
	PoolActive            float64 `json:"poolActive,omitempty"`
	PoolIdle              float64 `json:"poolIdle,omitempty"`
	PoolWaiting           float64 `json:"poolWaiting,omitempty"`
	PoolMax               float64 `json:"poolMax,omitempty"`
	PoolUtilizationPct    float64 `json:"poolUtilizationPct,omitempty"`
	PoolWaitMS            float64 `json:"poolWaitMs,omitempty"`
	ReplicationLagMS      float64 `json:"replicationLagMs,omitempty"`
	ObjectStorageTTFBMS   float64 `json:"objectStorageTtfbMs,omitempty"`
	ObjectStorageMBs      float64 `json:"objectStorageMbs,omitempty"`
	DBShare               float64 `json:"dbShare,omitempty"`
	NPlusOneFindingsCount int     `json:"nPlusOneFindingsCount,omitempty"`
}

type CacheMessagingLayer struct {
	Status              string  `json:"status"`
	CacheHitRatio       float64 `json:"cacheHitRatio,omitempty"`
	EvictionRateSec     float64 `json:"evictionRateSec,omitempty"`
	QueueDepth          float64 `json:"queueDepth,omitempty"`
	OldestMessageAgeSec float64 `json:"oldestMessageAgeSec,omitempty"`
	JobDurationP95MS    float64 `json:"jobDurationP95Ms,omitempty"`
}

type RuntimeLayer struct {
	Status            string  `json:"status"`
	GCPauseP95MS      float64 `json:"gcPauseP95Ms,omitempty"`
	EventLoopLagMS    float64 `json:"eventLoopLagMs,omitempty"`
	HeapUsedBytes     float64 `json:"heapUsedBytes,omitempty"`
	HeapLeakSlopeRate float64 `json:"heapLeakSlopeBytesSec,omitempty"`
	WorkerPoolUtilPct float64 `json:"workerPoolUtilPct,omitempty"`
	Goroutines        float64 `json:"goroutines,omitempty"`
}

type APILayer struct {
	Status           string  `json:"status"`
	RPS              float64 `json:"rps,omitempty"`
	ErrorRatePct     float64 `json:"errorRatePct,omitempty"`
	Client4xxPct     float64 `json:"client4xxPct,omitempty"`
	Server5xxPct     float64 `json:"server5xxPct,omitempty"`
	TimeoutRatePct   float64 `json:"timeoutRatePct,omitempty"`
	P50MS            float64 `json:"p50Ms,omitempty"`
	P95MS            float64 `json:"p95Ms,omitempty"`
	P99MS            float64 `json:"p99Ms,omitempty"`
	PayloadSizeByte  float64 `json:"payloadSizeBytes,omitempty"`
	SerializationMS  float64 `json:"serializationMs,omitempty"`
	GRPCP95MS        float64 `json:"grpcP95Ms,omitempty"`
	GraphQLP95MS     float64 `json:"graphqlP95Ms,omitempty"`
	WebSocketMsgRate float64 `json:"webSocketMsgRate,omitempty"`
}

type EndToEndLayer struct {
	Status            string                  `json:"status"`
	JourneyName       string                  `json:"journeyName,omitempty"`
	JourneyDurationMS float64                 `json:"journeyDurationMs,omitempty"`
	TraceID           string                  `json:"traceId,omitempty"`
	Steps             []journey.StepResult    `json:"steps,omitempty"`
	Waterfall         []journey.WaterfallSpan `json:"waterfall,omitempty"`
	Apdex             *journey.ApdexSummary   `json:"apdex,omitempty"`
}

func queryOptional(client *http.Client, promURL, expr string) (float64, bool) {
	s, err := queryFirst(client, promURL, expr)
	if err != nil || !s.Found {
		return 0, false
	}
	return s.Value, true
}

func queryFirstFound(client *http.Client, promURL string, exprs ...string) (float64, bool) {
	for _, expr := range exprs {
		if v, ok := queryOptional(client, promURL, expr); ok {
			return v, true
		}
	}
	return 0, false
}

func collectLiveLayers(client *http.Client, promURL, service, window string, containerCPU, hostCPU, httpP95, dbP95 float64, httpFound, dbFound bool) *LayerMetrics {
	layers := &LayerMetrics{}

	infra := &InfraLayer{Status: "missing", ContainerCPUCores: containerCPU}
	infraHit := false
	if hostCPU > 0 {
		infra.CPUUtilizationPct = hostCPU * 100
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(rate(node_cpu_seconds_total{mode="steal"}[`+window+`])) * 100`); ok {
		infra.CPUStealPct = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(node_load1)`); ok {
		infra.LoadAvg1m = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(node_load5)`); ok {
		infra.LoadAvg5m = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(node_context_switches_total[`+window+`]))`); ok {
		infra.ContextSwitchesSec = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(process_resident_memory_bytes{service_name=`+service+`})`); ok {
		infra.RSSBytes = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(node_memory_Cached_bytes)`); ok {
		infra.PageCacheBytes = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(node_vmstat_pswpin[`+window+`]) + rate(node_vmstat_pswpout[`+window+`]))`); ok {
		infra.SwapActivitySec = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(increase(node_vmstat_oom_kill[`+window+`]))`); ok {
		infra.OOMKills = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(node_disk_reads_completed_total[`+window+`]) + rate(node_disk_writes_completed_total[`+window+`]))`); ok {
		infra.DiskIOPS = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(node_disk_read_bytes_total[`+window+`]) + rate(node_disk_written_bytes_total[`+window+`])) / 1048576`); ok {
		infra.DiskThroughputMBs = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(rate(node_cpu_seconds_total{mode="iowait"}[`+window+`])) * 100`); ok {
		infra.IOWaitPct = v
		infraHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(container_cpu_cfs_throttled_periods_total{name!=""}[`+window+`])) / clamp_min(sum(rate(container_cpu_cfs_periods_total{name!=""}[`+window+`])), 1e-9)`); ok {
		infra.CPUThrottleRatio = v
		infraHit = true
	}
	if containerCPU > 0 {
		infraHit = true
		if quota, ok := queryOptional(client, promURL, `sum(container_spec_cpu_quota{name!=""}) / clamp_min(sum(container_spec_cpu_period{name!=""}), 1)`); ok && quota > 0 {
			infra.ContainerCPUUtilPct = (containerCPU / quota) * 100
		} else if cores, ok := queryOptional(client, promURL, `count(node_cpu_seconds_total{mode="idle"})`); ok && cores > 0 {
			infra.ContainerCPUUtilPct = (containerCPU / cores) * 100
		}
	}
	if infraHit {
		infra.Status = "measured"
	}
	layers.Infrastructure = infra

	dbLayer := &DatabaseLayer{Status: "missing"}
	dbHit := false
	if dbFound {
		dbLayer.QueryP95MS = dbP95 * 1000
		dbHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`histogram_quantile(0.50, sum(rate(db_client_operation_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`,
		`histogram_quantile(0.50, sum(rate(db_client_operation_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`,
	); ok {
		dbLayer.QueryP50MS = v
		dbHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`histogram_quantile(0.99, sum(rate(db_client_operation_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`,
		`histogram_quantile(0.99, sum(rate(db_client_operation_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`,
	); ok {
		dbLayer.QueryP99MS = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(pg_stat_database_blks_hit[`+window+`])) / clamp_min(sum(rate(pg_stat_database_blks_hit[`+window+`]) + rate(pg_stat_database_blks_read[`+window+`])), 1e-9)`); ok {
		dbLayer.BufferHitRatio = v
		dbHit = true
	}
	if v, ok := queryFirstFound(client, promURL, `sum(pg_locks_count{mode=~".*Exclusive.*"})`, `sum(db_client_lock_waits{service_name=`+service+`})`); ok {
		dbLayer.LockWaits = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(pg_stat_database_deadlocks[`+window+`]))`); ok {
		dbLayer.DeadlocksSec = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(db_client_connections_usage{service_name=`+service+`, state="used"})`); ok {
		dbLayer.PoolActive = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(db_client_connections_usage{service_name=`+service+`, state="idle"})`); ok {
		dbLayer.PoolIdle = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(db_client_connections_usage{service_name=`+service+`, state="waiting"})`); ok {
		dbLayer.PoolWaiting = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(db_client_connections_max{service_name=`+service+`})`); ok {
		dbLayer.PoolMax = v
		if v > 0 {
			dbLayer.PoolUtilizationPct = (dbLayer.PoolActive / v) * 100
		}
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.95, sum(rate(db_client_connection_wait_time_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`); ok {
		dbLayer.PoolWaitMS = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `max(pg_replication_lag_seconds) * 1000`); ok {
		dbLayer.ReplicationLagMS = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.95, sum(rate(s3_request_ttfb_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`); ok {
		dbLayer.ObjectStorageTTFBMS = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(pg_stat_statements_total_plan_time_seconds{service_name=`+service+`}[`+window+`])) / clamp_min(sum(rate(pg_stat_statements_calls_total{service_name=`+service+`}[`+window+`])), 1e-9) * 1000`); ok {
		dbLayer.PlanTimeMS = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(pg_stat_statements_total_exec_time_seconds{service_name=`+service+`}[`+window+`])) / clamp_min(sum(rate(pg_stat_statements_calls_total{service_name=`+service+`}[`+window+`])), 1e-9) * 1000`); ok {
		dbLayer.ExecTimeMS = v
		dbHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(s3_client_bytes_total{service_name=`+service+`}[`+window+`])) / 1048576`); ok {
		dbLayer.ObjectStorageMBs = v
		dbHit = true
	}
	if dbHit {
		dbLayer.Status = "measured"
	}
	layers.DatabaseStorage = dbLayer

	cacheLayer := &CacheMessagingLayer{Status: "missing"}
	cacheHit := false
	if v, ok := queryOptional(client, promURL, `sum(rate(redis_keyspace_hits_total[`+window+`])) / clamp_min(sum(rate(redis_keyspace_hits_total[`+window+`]) + rate(redis_keyspace_misses_total[`+window+`])), 1e-9)`); ok {
		cacheLayer.CacheHitRatio = v
		cacheHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(redis_evicted_keys_total[`+window+`]))`); ok {
		cacheLayer.EvictionRateSec = v
		cacheHit = true
	}
	if v, ok := queryFirstFound(client, promURL, `sum(messaging_client_backlog_messages{service_name=`+service+`})`, `sum(queue_depth{service_name=`+service+`})`); ok {
		cacheLayer.QueueDepth = v
		cacheHit = true
	}
	if v, ok := queryOptional(client, promURL, `max(messaging_client_oldest_message_age_seconds{service_name=`+service+`})`); ok {
		cacheLayer.OldestMessageAgeSec = v
		cacheHit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.95, sum(rate(messaging_process_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`); ok {
		cacheLayer.JobDurationP95MS = v
		cacheHit = true
	}
	if cacheHit {
		cacheLayer.Status = "measured"
	}
	layers.CacheMessaging = cacheLayer

	rtLayer := &RuntimeLayer{Status: "missing"}
	rtHit := false
	if v, ok := queryFirstFound(client, promURL,
		`max(runtime_gc_pause_ms{service_name=`+service+`})`,
		`histogram_quantile(0.95, sum(rate(process_runtime_jvm_gc_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`,
		`histogram_quantile(0.95, sum(rate(dotnet_gc_pause_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`,
	); ok {
		rtLayer.GCPauseP95MS = v
		rtHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`max(nodejs_eventloop_lag_ms{service_name=`+service+`})`,
		`histogram_quantile(0.95, sum(rate(nodejs_eventloop_delay_p95_seconds{service_name=`+service+`}[`+window+`]))) * 1000`,
	); ok {
		rtLayer.EventLoopLagMS = v
		rtHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`max(runtime_heap_used_bytes{service_name=`+service+`})`,
		`max(go_memstats_heap_alloc_bytes{service_name=`+service+`})`,
	); ok {
		rtLayer.HeapUsedBytes = v
		rtHit = true
	}
	if v, ok := queryOptional(client, promURL, `deriv(process_resident_memory_bytes{service_name=`+service+`}[`+window+`])`); ok {
		rtLayer.HeapLeakSlopeRate = v
		rtHit = true
	}
	if v, ok := queryOptional(client, promURL, `max(go_goroutines{service_name=`+service+`})`); ok {
		rtLayer.Goroutines = v
		rtHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`avg(runtime_worker_pool_utilization_ratio{service_name=`+service+`}) * 100`,
		`max(dotnet_threadpool_thread_count{service_name=`+service+`}) / clamp_min(max(dotnet_threadpool_max_threads{service_name=`+service+`}), 1) * 100`,
	); ok {
		rtLayer.WorkerPoolUtilPct = v
		rtHit = true
	}
	if rtHit {
		rtLayer.Status = "measured"
	}
	layers.ApplicationRuntime = rtLayer

	apiLayer := &APILayer{Status: "missing"}
	apiHit := false
	if httpFound {
		apiLayer.P95MS = httpP95
		apiHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`sum(rate(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`]))`,
		`sum(rate(http_server_request_duration_seconds_count{service_name=`+service+`}[`+window+`]))`,
	); ok {
		apiLayer.RPS = v
		apiHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`(sum(rate(http_server_duration_milliseconds_count{service_name=`+service+`,http_status_code=~"5.."}[`+window+`])) / clamp_min(sum(rate(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`])), 1e-9)) * 100`,
		`(sum(rate(http_server_request_duration_seconds_count{service_name=`+service+`,http_response_status_code=~"5.."}[`+window+`])) / clamp_min(sum(rate(http_server_request_duration_seconds_count{service_name=`+service+`}[`+window+`])), 1e-9)) * 100`,
	); ok {
		apiLayer.Server5xxPct = v
		apiHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`(sum(rate(http_server_duration_milliseconds_count{service_name=`+service+`,http_status_code=~"4.."}[`+window+`])) / clamp_min(sum(rate(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`])), 1e-9)) * 100`,
		`(sum(rate(http_server_request_duration_seconds_count{service_name=`+service+`,http_response_status_code=~"4.."}[`+window+`])) / clamp_min(sum(rate(http_server_request_duration_seconds_count{service_name=`+service+`}[`+window+`])), 1e-9)) * 100`,
	); ok {
		apiLayer.Client4xxPct = v
		apiHit = true
	}
	apiLayer.ErrorRatePct = apiLayer.Client4xxPct + apiLayer.Server5xxPct
	if v, ok := queryFirstFound(client, promURL,
		`histogram_quantile(0.50, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`,
		`histogram_quantile(0.50, sum(rate(http_server_request_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`,
	); ok {
		apiLayer.P50MS = v
		apiHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`histogram_quantile(0.99, sum(rate(http_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`,
		`histogram_quantile(0.99, sum(rate(http_server_request_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`,
	); ok {
		apiLayer.P99MS = v
		apiHit = true
	}
	if v, ok := queryFirstFound(client, promURL,
		`avg(rate(http_server_response_body_size_sum{service_name=`+service+`}[`+window+`]) / clamp_min(rate(http_server_response_body_size_count{service_name=`+service+`}[`+window+`]), 1e-9))`,
	); ok {
		apiLayer.PayloadSizeByte = v
		apiHit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.95, sum(rate(http_server_serialization_duration_seconds_bucket{service_name=`+service+`}[`+window+`])) by (le)) * 1000`); ok {
		apiLayer.SerializationMS = v
		apiHit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.95, sum(rate(rpc_server_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		apiLayer.GRPCP95MS = v
		apiHit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.95, sum(rate(graphql_operation_duration_milliseconds_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		apiLayer.GraphQLP95MS = v
		apiHit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(ws_messages_total{service_name=`+service+`}[`+window+`]))`); ok {
		apiLayer.WebSocketMsgRate = v
		apiHit = true
	}
	if apiHit {
		apiLayer.Status = "measured"
	}
	layers.APIEndpoint = apiLayer

	return layers
}

func collectPrometheusNetworkEdge(client *http.Client, promURL, service, window string) *network.Result {
	res := &network.Result{Status: "missing", Source: "prometheus"}
	hit := false
	if v, ok := queryOptional(client, promURL, `avg(edge_dns_lookup_ms{service_name=`+service+`})`); ok {
		res.DNSLookupMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(edge_tls_handshake_ms{service_name=`+service+`})`); ok {
		res.TLSHandshakeMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(edge_ttfb_ms{service_name=`+service+`})`); ok {
		res.TTFBMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `sum(rate(cdn_cache_hits_total{service_name=`+service+`}[`+window+`])) / clamp_min(sum(rate(cdn_cache_hits_total{service_name=`+service+`}[`+window+`]) + rate(cdn_cache_misses_total{service_name=`+service+`}[`+window+`])), 1e-9)`); ok {
		res.EdgeCacheHitRatio = v
		res.EdgeCacheHeadersObserved = true
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(network_packet_loss_ratio{service_name=`+service+`})`); ok {
		res.PacketLossRatio = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `avg(network_jitter_ms{service_name=`+service+`})`); ok {
		res.JitterMS = v
		hit = true
	}
	if !hit {
		return nil
	}
	res.Status = "measured"
	return res
}

func collectPrometheusFrontendRUM(client *http.Client, promURL, service, window string) *frontend.Result {
	res := &frontend.Result{Status: "missing", Source: "prometheus-rum"}
	hit := false
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_web_vital_ttfb_ms_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.TTFBMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_web_vital_fcp_ms_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.FCPMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_web_vital_lcp_ms_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.LCPMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_web_vital_inp_ms_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.INPMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_web_vital_cls_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.CLS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_web_vital_tbt_ms_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.TBTMS = v
		hit = true
	}
	if v, ok := queryOptional(client, promURL, `histogram_quantile(0.75, sum(rate(browser_hydration_duration_ms_bucket{service_name=`+service+`}[`+window+`])) by (le))`); ok {
		res.HydrationMS = v
		res.HydrationSource = "prometheus-rum"
		hit = true
	}
	if !hit {
		return nil
	}
	res.Status = "measured"
	res.Budgets = frontend.EvaluateBudgets(*res)
	return res
}

func collectPrometheusApdex(client *http.Client, promURL, service, window string, thresholdMS float64) *EndToEndLayer {
	if thresholdMS <= 0 {
		thresholdMS = 500
	}
	leT := strconv.FormatFloat(thresholdMS, 'f', -1, 64)
	le4T := strconv.FormatFloat(thresholdMS*4, 'f', -1, 64)
	total, okTotal := queryOptional(client, promURL, `sum(increase(http_server_duration_milliseconds_count{service_name=`+service+`}[`+window+`]))`)
	sat, okSat := queryOptional(client, promURL, fmt.Sprintf(`sum(increase(http_server_duration_milliseconds_bucket{service_name=%s,le=%q}[%s]))`, service, leT, window))
	tolEnd, okTol := queryOptional(client, promURL, fmt.Sprintf(`sum(increase(http_server_duration_milliseconds_bucket{service_name=%s,le=%q}[%s]))`, service, le4T, window))
	if !okTotal || total <= 0 || !okSat {
		leTSec := strconv.FormatFloat(thresholdMS/1000.0, 'f', -1, 64)
		le4TSec := strconv.FormatFloat((thresholdMS*4)/1000.0, 'f', -1, 64)
		total, okTotal = queryOptional(client, promURL, `sum(increase(http_server_request_duration_seconds_count{service_name=`+service+`}[`+window+`]))`)
		sat, okSat = queryOptional(client, promURL, fmt.Sprintf(`sum(increase(http_server_request_duration_seconds_bucket{service_name=%s,le=%q}[%s]))`, service, leTSec, window))
		tolEnd, okTol = queryOptional(client, promURL, fmt.Sprintf(`sum(increase(http_server_request_duration_seconds_bucket{service_name=%s,le=%q}[%s]))`, service, le4TSec, window))
	}
	if !okTotal || total <= 0 || !okSat {
		return nil
	}
	if !okTol || tolEnd < sat {
		tolEnd = sat
	}
	tol := tolEnd - sat
	frust := total - tolEnd
	if frust < 0 {
		frust = 0
	}
	score := (sat + 0.5*tol) / total
	if score > 1 {
		score = 1
	}
	if score < 0 {
		score = 0
	}
	rating := "Unacceptable"
	switch {
	case score >= 0.94:
		rating = "Excellent"
	case score >= 0.85:
		rating = "Good"
	case score >= 0.70:
		rating = "Fair"
	case score >= 0.50:
		rating = "Poor"
	}
	_ = strings.TrimSpace
	return &EndToEndLayer{
		Status: "measured",
		Apdex: &journey.ApdexSummary{
			Score:       score,
			ThresholdMS: thresholdMS,
			Satisfied:   int(math.Round(sat)),
			Tolerating:  int(math.Round(tol)),
			Frustrated:  int(math.Round(frust)),
			Total:       int(math.Round(total)),
			Rating:      rating,
		},
	}
}

func computeDBShare(ev evidence.Result, dbSumRate, httpSumRate float64) float64 {
	if len(ev.Traces) > 0 && len(ev.Spans) > 0 {
		traceDur := make(map[string]float64, len(ev.Traces))
		for _, tr := range ev.Traces {
			if tr.TraceID != "" && tr.DurationMS > 0 {
				traceDur[tr.TraceID] = tr.DurationMS
			}
		}
		dbByTrace := map[string]float64{}
		for _, sp := range ev.Spans {
			if sp.Kind == "database" && sp.TraceID != "" && sp.DurationMS > 0 {
				dbByTrace[sp.TraceID] += sp.DurationMS
			}
		}
		var ratios []float64
		for id, dur := range traceDur {
			if dbDur, ok := dbByTrace[id]; ok && dur > 0 {
				r := dbDur / dur
				if r > 1 {
					r = 1
				}
				ratios = append(ratios, r)
			}
		}
		if len(ratios) > 0 {
			sort.Float64s(ratios)
			return ratios[len(ratios)/2]
		}
	}
	if httpSumRate > 0 && dbSumRate > 0 {
		r := dbSumRate / httpSumRate
		if r > 1 {
			r = 1
		}
		if !math.IsNaN(r) && !math.IsInf(r, 0) {
			return r
		}
	}
	return 0
}

func attachLayerMeasurements(measurements map[string]Measurement, layers *LayerMetrics) {
	if measurements == nil || layers == nil {
		return
	}
	if layers.NetworkEdge != nil && layers.NetworkEdge.Status == "measured" {
		measurements["networkDns"] = Measurement{Status: "measured", Scope: "target", Source: layers.NetworkEdge.Source, Unit: "milliseconds", Value: layers.NetworkEdge.DNSLookupMS}
		measurements["networkTcp"] = Measurement{Status: "measured", Scope: "target", Source: layers.NetworkEdge.Source, Unit: "milliseconds", Value: layers.NetworkEdge.TCPConnectMS}
		measurements["networkTls"] = Measurement{Status: "measured", Scope: "target", Source: layers.NetworkEdge.Source, Unit: "milliseconds", Value: layers.NetworkEdge.TLSHandshakeMS}
		measurements["networkTtfb"] = Measurement{Status: "measured", Scope: "target", Source: layers.NetworkEdge.Source, Unit: "milliseconds", Value: layers.NetworkEdge.TTFBMS}
		measurements["networkJitter"] = Measurement{Status: "measured", Scope: "target", Source: layers.NetworkEdge.Source, Unit: "milliseconds", Value: layers.NetworkEdge.JitterMS}
	}
	if layers.Frontend != nil && layers.Frontend.Status == "measured" {
		src := layers.Frontend.Source
		measurements["frontendTtfb"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "milliseconds", Value: layers.Frontend.TTFBMS}
		measurements["frontendFcp"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "milliseconds", Value: layers.Frontend.FCPMS}
		measurements["frontendLcp"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "milliseconds", Value: layers.Frontend.LCPMS}
		measurements["frontendInp"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "milliseconds", Value: layers.Frontend.INPMS}
		measurements["frontendCls"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "score", Value: layers.Frontend.CLS}
		measurements["frontendTbt"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "milliseconds", Value: layers.Frontend.TBTMS}
		measurements["frontendHydration"] = Measurement{Status: "measured", Scope: "target", Source: src, Unit: "milliseconds", Value: layers.Frontend.HydrationMS}
	}
	if layers.EndToEnd != nil && layers.EndToEnd.Apdex != nil {
		measurements["apdexScore"] = Measurement{Status: "measured", Scope: "target", Source: "apdex", Unit: "score", Value: layers.EndToEnd.Apdex.Score}
	}
}
