export type Complaint = {
  id: string;
  reference: string;
  title: string;
  category: string;
  description?: string;
  location: string;
  status: string;
  priority: string;
  assigned_to: string | null;
  version: number;
  created_at: string;
  updated_at: string;
  due_at: string;
};
export type CaseDetail = {
  activity_offset: number;
  activity_limit: number;
  has_older_activity: boolean;
  complaint: Complaint;
  messages: {
    id: string;
    internal: boolean;
    body: string;
    from_staff: boolean;
    created_at: string;
  }[];
  history: {
    id: string;
    action: string;
    previous_status: string;
    status: string;
    reason: string;
    created_at: string;
  }[];
};
export const caseStatuses = [
  "SUBMITTED",
  "PENDING_REVIEW",
  "UNDER_REVIEW",
  "ASSIGNED",
  "IN_PROGRESS",
  "AWAITING_USER",
  "RESOLVED",
  "CLOSED",
  "REJECTED",
  "ESCALATED",
];
export const caseLabel = (value: string) =>
  value
    .toLowerCase()
    .replaceAll("_", " ")
    .replace(/^./, (c) => c.toUpperCase());
