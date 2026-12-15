export type DestinationKind = "email" | "discord" | "slack";

// A place alerts are sent, from the hub's admin-only /notifications API.
export interface NotificationDestination {
  id: number;
  kind: DestinationKind;
  target: string; // email address or webhook URL
  enabled: boolean;
  created_at: number; // unix seconds
}

export interface NotificationList {
  data: NotificationDestination[];
  // False when the hub's MAIL_* settings are missing: email can't be sent.
  email_configured: boolean;
}
