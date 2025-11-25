"use client";

import dynamic from "next/dynamic";

const ExploreInner = dynamic(() => import("./ExploreInner"), {
  ssr: false,
  loading: () => (
    <section id="explore" className="section">
      <div className="container">
        <h2>Explore by map</h2>
        <div className="map-frame" style={{ height: 420, width: "100%" }} />
      </div>
    </section>
  ),
});

export default function Explore() {
  return <ExploreInner />;
}
