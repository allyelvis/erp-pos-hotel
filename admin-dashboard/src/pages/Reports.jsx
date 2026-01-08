import { useEffect, useState } from "react";
import api from "../api";

export default function Reports() {
  const [revenue, setRevenue] = useState(0);

  useEffect(() => {
    api.get("/reports").then(res => setRevenue(res.data.revenue || 0));
  }, []);

  return (
    <>
      <h2>📈 Reports</h2>
      <p>Total Revenue: ${revenue}</p>
    </>
  );
}
