import { useAuth } from '../hooks/use-auth';
import { ThemeToggle } from '../components/ThemeToggle';
import { useLogout } from '../hooks/auth/auth-queries';

export function MainPage() {
  const { user } = useAuth();
  const logout = useLogout();

  return (
    <div className="min-h-screen bg-white dark:bg-gray-900">
      <header className="bg-white dark:bg-gray-800 shadow">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex items-center justify-between">
            <h1 className="text-xl font-semibold text-gray-900 dark:text-white">Dashboard</h1>
            <div className="flex items-center space-x-4">
              <ThemeToggle />
              <div className="flex items-center">
                <span className="text-gray-900 dark:text-white mr-4">{user?.full_name}</span>
                <button
                  onClick={() => logout.mutate()}
                  className="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-offset-2 focus-visible:outline-primary-600"
                >
                  Sign out
                </button>
              </div>
            </div>
          </div>
        </div>
      </header>

      <main>
        <div className="mx-auto max-w-7xl py-6 sm:px-6 lg:px-8">
          {/* Your main content goes here */}
          <div className="px-4 py-6 sm:px-0">
            <div className="rounded-lg border-4 border-dashed border-gray-200 dark:border-gray-700 p-4 min-h-[80vh]">
              <p className="text-gray-900 dark:text-white">Welcome to your dashboard!</p>
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}
