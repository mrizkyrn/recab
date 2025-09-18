import './index.css';
import { ThemeProvider } from './contexts/ThemeProvider';
import { ThemeToggle } from './components/ThemeToggle';

function App() {
  return (
    <ThemeProvider>
      <div className="min-h-screen bg-background dark:bg-dark-background text-foreground dark:text-dark-foreground transition-colors duration-300">
        <header className="p-4 flex justify-between items-center">
          <h1 className="text-3xl font-bold">Hello world!</h1>
          <ThemeToggle />
        </header>
      </div>
    </ThemeProvider>
  );
}

export default App;
