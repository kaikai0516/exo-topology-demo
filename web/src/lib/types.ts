export interface GPU {
  vendor: string;
  model: string;
  index?: number;
  memory_total_bytes?: number;
  memory_used_bytes?: number;
  utilization_percent?: number;
  temperature_celsius?: number;
}

export interface Node {
  id: string;
  hostname: string;
  addresses?: string[];
  os_name?: string;
  os_version?: string;
  kernel?: string;
  architecture?: string;
  cpu_model?: string;
  cpu_cores?: number;
  cpu_usage_percent?: number;
  memory_total_bytes?: number;
  memory_used_bytes?: number;
  disk_total_bytes?: number;
  disk_used_bytes?: number;
  gpus?: GPU[];
  agent_version?: string;
  collected_at?: string;
  last_seen?: string;
  online: boolean;
}

export interface Center {
  id: string;
  hostname: string;
  address: string;
  addresses?: string[];
  os_name?: string;
  os_version?: string;
  kernel?: string;
  architecture?: string;
  cpu_model?: string;
  cpu_cores?: number;
  cpu_usage_percent?: number;
  memory_total_bytes?: number;
  memory_used_bytes?: number;
  disk_total_bytes?: number;
  disk_used_bytes?: number;
  gpus?: GPU[];
  collected_at?: string;
  online: boolean;
}

export interface Topology {
  center: Center;
  nodes: Node[];
}

export type ConnectionState = "connecting" | "live" | "error";
