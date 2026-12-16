declare global {
	namespace App {
		interface PageData {
			workspace: import('$lib/domain/types').DashboardData;
			specimen: import('$lib/domain/types').DashboardData;
			extentStatus: import('$lib/domain/types').ExtentStatus;
		}
	}
}

export {};
