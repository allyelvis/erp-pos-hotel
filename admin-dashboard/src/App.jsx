import Dashboard from "./pages/Dashboard";
import Rooms from "./pages/Rooms";
import Menu from "./pages/Menu";
import Inventory from "./pages/Inventory";
import Reports from "./pages/Reports";

export default function App() {
  return (
    <div className="container">
      <h1>AENZBI Admin Dashboard</h1>

      <Dashboard />
      <Rooms />
      <Menu />
      <Inventory />
      <Reports />
    </div>
  );
}
