package config

import "strings"

// BuiltIn returns the demo content used when no scenario file is given. The
// same content is written to scenarios.json so it can be edited on the spot.
func BuiltIn() *Scenarios {
	facilities := []Facility{
		{Name: "oslo", Region: "eu-north", Latency: 14, Uplink: "40 Gbps"},
		{Name: "bergen", Region: "eu-north", Latency: 31, Uplink: "10 Gbps"},
		{Name: "trondheim", Region: "eu-north", Latency: 44, Uplink: "10 Gbps"},
		{Name: "skien", Region: "eu-north", Latency: 19, Uplink: "10 Gbps"},
		{Name: "tromsø", Region: "eu-north", Latency: 58, Uplink: "10 Gbps"},
	}

	transfers := []Transfer{
		{
			File: "manifest.csv", From: "oslo", To: "bergen",
			Size: 4812390, Chunks: 48, Checksum: "sha256:9c1f4b2ae7d0",
			Retries: 1, ETag: "\"6f3ad91c0e5b\"",
		},
		{
			File: "telemetry-2026-12-04.log", From: "oslo", To: "bergen",
			Size: 18233776, Chunks: 96, Checksum: "sha256:41ab77c9e210",
			Retries: 2, ETag: "\"b18c7e44a902\"",
		},
		{
			File: "inventory.parquet", From: "bergen", To: "oslo",
			Size: 137904512, Chunks: 128, Checksum: "sha256:7de2035fb9a1",
			Retries: 0, ETag: "\"0fd3ab7719ce\"",
		},
		{
			File: "facility-report.pdf", From: "bergen", To: "oslo",
			Size: 2204160, Chunks: 24, Checksum: "sha256:5c8a1d09fb43",
			Retries: 1, ETag: "\"ae71b0c94f28\"",
		},
		{
			File: "sensor-grid-2026-11-30.parquet", From: "oslo", To: "bergen",
			Size: 51380224, Chunks: 64, Checksum: "sha256:c4e8a017bb52",
			Retries: 1, ETag: "\"d2f5190a7c31\"",
		},
		{
			File: "oslo-index.parquet", From: "bergen", To: "oslo",
			Size: 12582912, Chunks: 32, Checksum: "sha256:19f8c5a3d0e7",
			Retries: 0, ETag: "\"7b21e0f4c93a\"",
		},
	}

	telemetry := []TelemetryLine{
		{Time: "2026-12-04T09:14:02.011Z", Source: "oslo", Text: "INFO  grid=4711  link up 400G/800G carrier detected"},
		{Time: "2026-12-04T09:14:02.073Z", Source: "oslo", Text: "INFO  grid=4711  rtt 14.2ms to eu-north-1"},
		{Time: "2026-12-04T09:14:02.135Z", Source: "queue", Text: "INFO  q=ingress  accepted 4096 objects window 1MiB"},
		{Time: "2026-12-04T09:14:02.197Z", Source: "auth", Text: "INFO  auth=sigv4  handshake ok key rotated ttl 900s"},
		{Time: "2026-12-04T09:14:02.259Z", Source: "oslo", Text: "INFO  grid=4711  queue depth 0 congestion window 4MiB"},
		{Time: "2026-12-04T09:14:02.321Z", Source: "netmon", Text: "INFO  net=oslo-01  ingress 812MiB/s egress 806MiB/s"},
		{Time: "2026-12-04T09:14:02.383Z", Source: "scheduler", Text: "INFO  job=copy   chunk 1/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:02.445Z", Source: "oslo", Text: "WARN  grid=4711  packet loss 0.041% on the north link"},
		{Time: "2026-12-04T09:14:02.507Z", Source: "skien", Text: "INFO  grid=8802  coldstore write headroom 71%"},
		{Time: "2026-12-04T09:14:02.569Z", Source: "scheduler", Text: "INFO  job=copy   chunk 2/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:02.631Z", Source: "netmon", Text: "INFO  net=oslo-01  rtt 14.9ms jitter 0.4ms loss 0.004%"},
		{Time: "2026-12-04T09:14:02.693Z", Source: "oslo", Text: "INFO  grid=4711  retry 1 scheduled backoff 250ms"},
		{Time: "2026-12-04T09:14:02.755Z", Source: "skien", Text: "INFO  grid=8802  object lock engaged retention 30d"},
		{Time: "2026-12-04T09:14:02.817Z", Source: "skien", Text: "INFO  grid=8802  multipart upload initiated parts 48"},
		{Time: "2026-12-04T09:14:02.879Z", Source: "scheduler", Text: "INFO  job=copy   chunk 3/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:02.941Z", Source: "netmon", Text: "INFO  net=oslo-01  ingress 798MiB/s egress 790MiB/s"},
		{Time: "2026-12-04T09:14:03.003Z", Source: "auth", Text: "INFO  auth=sigv4  token refreshed ttl 900s"},
		{Time: "2026-12-04T09:14:03.065Z", Source: "oslo", Text: "INFO  grid=4711  tls session resumption 1-RTT"},
		{Time: "2026-12-04T09:14:03.127Z", Source: "tromsø", Text: "INFO  grid=3357  gateway accepting inbound connections"},
		{Time: "2026-12-04T09:14:03.189Z", Source: "tromsø", Text: "INFO  grid=3357  rtt 58ms to eu-north-1 wan accel on"},
		{Time: "2026-12-04T09:14:03.251Z", Source: "scheduler", Text: "INFO  job=copy   chunk 4/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:03.313Z", Source: "netmon", Text: "INFO  net=oslo-01  retransmit window opened 1 packet"},
		{Time: "2026-12-04T09:14:03.375Z", Source: "bergen", Text: "INFO  grid=2255  disk io wait 3.1ms queue 0"},
		{Time: "2026-12-04T09:14:03.437Z", Source: "oslo", Text: "INFO  grid=4711  retry 1 cleared stream resumed"},
		{Time: "2026-12-04T09:14:03.499Z", Source: "scheduler", Text: "INFO  job=copy   chunk 5/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:03.561Z", Source: "skien", Text: "INFO  grid=8802  part 1 accepted etag pending"},
		{Time: "2026-12-04T09:14:03.623Z", Source: "netmon", Text: "INFO  net=oslo-01  ingress 806MiB/s egress 811MiB/s"},
		{Time: "2026-12-04T09:14:03.685Z", Source: "oslo", Text: "INFO  grid=4711  checksum sha256 rolling"},
		{Time: "2026-12-04T09:14:03.747Z", Source: "scheduler", Text: "INFO  job=copy   chunk 6/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:03.809Z", Source: "skien", Text: "INFO  grid=8802  part 2 accepted etag pending"},
		{Time: "2026-12-04T09:14:03.871Z", Source: "netmon", Text: "INFO  net=oslo-01  throughput 1.9GiB/s window 4MiB"},
		{Time: "2026-12-04T09:14:03.933Z", Source: "tromsø", Text: "WARN  grid=3357  rate limit 8.4GiB/s approached"},
		{Time: "2026-12-04T09:14:03.995Z", Source: "scheduler", Text: "INFO  job=copy   chunk 7/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:04.057Z", Source: "trondheim", Text: "INFO  grid=6401  sensor ring buffer 88% full"},
		{Time: "2026-12-04T09:14:04.119Z", Source: "oslo", Text: "INFO  grid=4711  cpu 34% gc pause 2ms"},
		{Time: "2026-12-04T09:14:04.181Z", Source: "netmon", Text: "INFO  net=oslo-01  ingress 800MiB/s egress 797MiB/s"},
		{Time: "2026-12-04T09:14:04.243Z", Source: "scheduler", Text: "INFO  job=copy   chunk 8/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:04.305Z", Source: "bergen", Text: "INFO  grid=2255  draining bucket 0 pending"},
		{Time: "2026-12-04T09:14:04.367Z", Source: "tromsø", Text: "INFO  grid=3357  multipart complete parts 96 etag pending"},
		{Time: "2026-12-04T09:14:04.429Z", Source: "scheduler", Text: "INFO  job=copy   chunk 9/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:04.491Z", Source: "netmon", Text: "INFO  net=oslo-01  rtt 14.1ms jitter 0.3ms loss 0.002%"},
		{Time: "2026-12-04T09:14:04.553Z", Source: "oslo", Text: "INFO  grid=4711  all chunks acknowledged"},
		{Time: "2026-12-04T09:14:04.615Z", Source: "scheduler", Text: "INFO  job=copy   manifest.csv transferred in 2.4s"},
		{Time: "2026-12-04T09:14:04.677Z", Source: "trondheim", Text: "ERROR grid=6401  sensor grid=6401 dropped 3 packets"},
		{Time: "2026-12-04T09:14:04.739Z", Source: "scheduler", Text: "INFO  job=copy   retry 2 scheduled backoff 500ms"},
		{Time: "2026-12-04T09:14:04.801Z", Source: "netmon", Text: "INFO  net=oslo-01  ingress 803MiB/s egress 799MiB/s"},
		{Time: "2026-12-04T09:14:04.863Z", Source: "oslo", Text: "INFO  grid=4711  retry 2 cleared stream resumed"},
		{Time: "2026-12-04T09:14:04.925Z", Source: "skien", Text: "INFO  grid=8802  object stored tier cold"},
		{Time: "2026-12-04T09:14:04.987Z", Source: "scheduler", Text: "INFO  job=copy   chunk 10/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:05.049Z", Source: "tromsø", Text: "INFO  grid=3357  wan accelerator engaged loss 0%"},
		{Time: "2026-12-04T09:14:05.111Z", Source: "netmon", Text: "INFO  net=oslo-01  checksum sha256 verified"},
		{Time: "2026-12-04T09:14:05.173Z", Source: "bergen", Text: "INFO  grid=2255  index rebuilt in 1.2s"},
		{Time: "2026-12-04T09:14:05.235Z", Source: "scheduler", Text: "INFO  job=copy   chunk 11/48 dispatched size 100KiB"},
		{Time: "2026-12-04T09:14:05.297Z", Source: "oslo", Text: "INFO  grid=4711  link idle next object queued"},
	}

	tree := []TreeEntry{
		{Path: "manifest.csv", Kind: "file", Size: 4812390, Children: 0},
		{Path: "telemetry-2026-12-04.log", Kind: "file", Size: 18233776, Children: 0},
		{Path: "inventory.parquet", Kind: "file", Size: 137904512, Children: 0},
		{Path: "facility-report.pdf", Kind: "file", Size: 2204160, Children: 0},
		{Path: "sensor-grid-2026-11-30.parquet", Kind: "file", Size: 51380224, Children: 0},
		{Path: "oslo-index.parquet", Kind: "file", Size: 12582912, Children: 0},
		{Path: "reports/", Kind: "dir", Size: 0, Children: 3},
		{Path: "reports/2026/", Kind: "dir", Size: 0, Children: 3},
		{Path: "reports/2026/december/", Kind: "dir", Size: 0, Children: 3},
		{Path: "reports/2026/december/facility-report.pdf", Kind: "file", Size: 2204160, Children: 0},
		{Path: "reports/2026/december/manifest.csv", Kind: "file", Size: 4812390, Children: 0},
		{Path: "reports/2026/december/checksums.sha256", Kind: "file", Size: 4096, Children: 0},
		{Path: "reports/2026/november/", Kind: "dir", Size: 0, Children: 2},
		{Path: "reports/2026/november/inventory.parquet", Kind: "file", Size: 137904512, Children: 0},
		{Path: "reports/2026/summary.md", Kind: "file", Size: 31840, Children: 0},
		{Path: "raw/", Kind: "dir", Size: 0, Children: 4},
		{Path: "raw/telemetry/", Kind: "dir", Size: 0, Children: 2},
		{Path: "raw/telemetry/2026-12-04.log", Kind: "file", Size: 18233776, Children: 0},
		{Path: "raw/telemetry/2026-12-03.log", Kind: "file", Size: 17884112, Children: 0},
		{Path: "raw/inventory.parquet", Kind: "file", Size: 137904512, Children: 0},
		{Path: "raw/checksums.sha256", Kind: "file", Size: 4096, Children: 0},
		{Path: "raw/quarterly report.txt", Kind: "file", Size: 25690, Children: 0},
		{Path: "meta/", Kind: "dir", Size: 0, Children: 3},
		{Path: "meta/manifest.json", Kind: "file", Size: 12288, Children: 0},
		{Path: "meta/facilities.yaml", Kind: "file", Size: 2048, Children: 0},
		{Path: "meta/.partial", Kind: "file", Size: 0, Children: 0},
		{Path: "archive/", Kind: "dir", Size: 0, Children: 2},
		{Path: "archive/2025/", Kind: "dir", Size: 0, Children: 2},
		{Path: "archive/2025/manifest.csv", Kind: "file", Size: 4291072, Children: 0},
		{Path: "archive/2025/inventory.parquet", Kind: "file", Size: 131072000, Children: 0},
		{Path: "incoming/", Kind: "dir", Size: 0, Children: 2},
		{Path: "incoming/pending/", Kind: "dir", Size: 0, Children: 1},
		{Path: "incoming/pending/sensor-grid-2026-11-30.parquet", Kind: "file", Size: 51380224, Children: 0},
	}

	manifest := "" +
		"object,facility,size_bytes,checksum,etag\n" +
		"manifest.csv,bergen,4812390,9c1f4b2ae7d0,6f3ad91c0e5b\n" +
		"telemetry-2026-12-04.log,bergen,18233776,41ab77c9e210,b18c7e44a902\n" +
		"inventory.parquet,oslo,137904512,7de2035fb9a1,0fd3ab7719ce\n" +
		"facility-report.pdf,oslo,2204160,5c8a1d09fb43,ae71b0c94f28\n" +
		"sensor-grid-2026-11-30.parquet,bergen,51380224,c4e8a017bb52,d2f5190a7c31\n" +
		"oslo-index.parquet,oslo,12582912,19f8c5a3d0e7,7b21e0f4c93a\n" +
		""

	// The gateway log holds the same lines as the telemetry feed, so it is
	// rendered from that feed instead of being written out a second time.
	var gateway strings.Builder
	for _, line := range telemetry {
		gateway.WriteString(line.String())
		gateway.WriteString("\n")
	}

	return &Scenarios{
		Facilities: facilities,
		Transfers:  transfers,
		Telemetry:  telemetry,
		Tree:       tree,
		Files: map[string]string{
			"manifest.csv":          manifest,
			"gateway-telemetry.log": gateway.String(),
		},
	}
}
