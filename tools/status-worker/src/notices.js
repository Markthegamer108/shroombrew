// Manual status notices (maintenance windows and announcements).
// Same format as the old /etc/status-monitor/notices.json:
//   { "type": "maintenance", "starts": "2026-12-25T02:00:00Z", "ends": "2026-12-25T03:00:00Z",
//     "components": ["shop-web"], "title": "...", "body": "..." }
// A maintenance notice is only shown (and marks its components as under
// maintenance) between starts and ends. Announcements are always shown.
export const NOTICES = [];
