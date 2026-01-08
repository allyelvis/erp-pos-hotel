import { useEffect, useState } from "react";
import api from "../api";

export default function Rooms() {
  const [rooms, setRooms] = useState([]);

  useEffect(() => {
    api.get("/hotel/rooms").then(res => setRooms(res.data));
  }, []);

  return (
    <>
      <h2>🏨 Rooms</h2>
      <ul>
        {rooms.map(r => (
          <li key={r.id}>{r.number} - {r.type} - ${r.price}</li>
        ))}
      </ul>
    </>
  );
}
