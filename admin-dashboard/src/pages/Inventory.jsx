import { useEffect, useState } from "react";
import api from "../api";

export default function Inventory() {
  const [items, setItems] = useState([]);

  useEffect(() => {
    api.get("/erp/inventory").then(res => setItems(res.data));
  }, []);

  return (
    <>
      <h2>📦 Inventory</h2>
      <ul>
        {items.map(i => (
          <li key={i.id}>{i.name} ({i.quantity})</li>
        ))}
      </ul>
    </>
  );
}
