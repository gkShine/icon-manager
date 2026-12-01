export interface JobContext {
  taskId: number;
  isCancelled: () => Promise<boolean>;
}

export interface JobResult {
  [key: string]: unknown;
}

export type JobRunner = (payload: any, ctx: JobContext) => Promise<JobResult>;

export const ENGINE_VERSION = '0.1.0';