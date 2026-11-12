declare global {
	namespace App {
		interface Locals {
			user?: { id: string; email: string; display_name: string };
		}
	}
}
export {};
