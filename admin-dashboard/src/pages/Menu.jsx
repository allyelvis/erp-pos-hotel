import { useEffect, useState } from "react";
import api from "../api";

export default function Menu() {
  const [menu, setMenu] = useState([]);

  useEffect(() => {
    api.get("/pos/menu").then(res => setMenu(res.data));
  }, []);

  return (
    <>
      <h2>🍽 Menu</h2>
      <ul>
        {menu.map(m => (
          <li key={m.id}>{m.name} - ${m.price}</li>
        ))}
      </ul>
    </>
  );
}
