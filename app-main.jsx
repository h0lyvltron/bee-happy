import { useState, useEffect, useCallback } from "react"

// ─── Google Font ────────────────────────────────────────────────────
const fontLink = document.createElement("link")
fontLink.rel = "stylesheet"
fontLink.href = "https://fonts.googleapis.com/css2?family=Nunito:wght@400;600;700;800;900&display=swap"
document.head.appendChild(fontLink)

// ─── Constants ──────────────────────────────────────────────────────
const BREEDS  = ["Saskatraz","Italian","Carniolan","Golden West","Caucasian"]
const QUEENS  = ["Marked","Unmarked"]
const SIZES   = ["3 lb","4 lb"]
const DAYS    = ["Day 1","Day 2","Day 3"]
const OK = "bee-app-orders-v1"
const IK = "bee-app-inv-v1"

function pKey(type, size, breed, queen, day) {
  return `${type}||${size}||${breed}||${queen}||${day}`
}

function defaultInv() {
  const inv = {}
  DAYS.forEach(day => {
    SIZES.forEach(size => BREEDS.forEach(breed => QUEENS.forEach(queen => {
      inv[pKey("Package", size, breed, queen, day)] = 0
    })))
    BREEDS.forEach(breed => QUEENS.forEach(queen => {
      inv[pKey("Nuc", "N/A", breed, queen, day)] = 0
    }))
  })
  return inv
}

// ─── Styles ─────────────────────────────────────────────────────────
const C = {
  honey:"#E8921C", honeyDark:"#C47A15", honeyLight:"#FEF3DC",
  cream:"#FDFAF3", dark:"#1A1A1A", mid:"#4A4A4A", muted:"#8A8A8A",
  border:"#E8E2D8", white:"#FFFFFF",
  green:"#1A7A40", greenLight:"#D4F5E2",
  red:"#C0392B", redLight:"#FADBD8",
  orange:"#E67E22", orangeLight:"#FDEBD0",
  blue:"#1A6FAF", blueLight:"#D4E8F5",
}

const F = `'Nunito', sans-serif`

const css = {
  page: { display:"flex", flexDirection:"column", height:"100vh", background:C.cream, fontFamily:F, overflow:"hidden" },
  header: (bg) => ({ background:bg, padding:"14px 18px 12px", flexShrink:0 }),
  headerRow: { display:"flex", alignItems:"center", justifyContent:"space-between" },
  headerTitle: { color:C.white, fontWeight:900, fontSize:19, textAlign:"center", lineHeight:1.2 },
  headerSub: { color:"rgba(255,255,255,0.75)", fontSize:12, textAlign:"center", marginTop:2 },
  backBtn: { background:"rgba(255,255,255,0.2)", border:"none", color:C.white, fontWeight:800, fontSize:14, padding:"8px 14px", borderRadius:10, cursor:"pointer", minWidth:60 },
  dayTabs: { display:"flex", gap:8, marginTop:11 },
  dayTab: (active, activeColor) => ({
    flex:1, padding:"9px 4px", borderRadius:9,
    background: active ? C.white : "rgba(255,255,255,0.22)",
    color: active ? activeColor : C.white,
    fontWeight:800, fontSize:13, border:"none", cursor:"pointer"
  }),
  searchWrap: { marginTop:10 },
  searchInput: {
    width:"100%", padding:"14px 18px", fontSize:17, borderRadius:12,
    border:"none", background:"rgba(255,255,255,0.97)",
    boxSizing:"border-box", outline:"none", fontFamily:F, fontWeight:600
  },
  scrollArea: { flex:1, overflowY:"auto", padding:"12px 16px" },
  orderCard: (checkedIn) => ({
    width:"100%", background: checkedIn ? C.greenLight : C.white,
    border:`2px solid ${checkedIn ? C.green : C.border}`,
    borderRadius:14, padding:"16px", marginBottom:10,
    textAlign:"left", cursor:"pointer", display:"block"
  }),
  orderName: { fontSize:19, fontWeight:800, color:C.dark },
  orderPhone: { fontSize:13, color:C.muted, marginTop:2 },
  orderDetail: { marginTop:6, fontSize:14, color:C.mid },
  badge: (color, bg) => ({
    background:bg, color, borderRadius:20, padding:"4px 11px",
    fontSize:12, fontWeight:800, display:"inline-block"
  }),
  overlay: {
    position:"fixed", inset:0, background:"rgba(0,0,0,0.52)",
    display:"flex", alignItems:"flex-end", zIndex:1000
  },
  sheet: {
    background:C.white, borderRadius:"22px 22px 0 0",
    padding:"24px 20px 40px", width:"100%", maxHeight:"90vh",
    overflowY:"auto", boxSizing:"border-box"
  },
  postIt: {
    background:"#FFF9C4", border:"1.5px solid #ECDD82",
    borderRadius:10, padding:"16px 20px", marginBottom:18,
    boxShadow:"2px 3px 10px rgba(0,0,0,0.13)"
  },
  postItLabel: { fontSize:11, color:"#8A7A30", textTransform:"uppercase", letterSpacing:1, marginBottom:8, fontWeight:700 },
  postItText: { fontSize:22, fontWeight:900, color:C.dark, lineHeight:1.45 },
  bigBtn: (bg) => ({
    width:"100%", padding:"19px", background:bg, color:C.white,
    border:"none", borderRadius:14, fontSize:18, fontWeight:900,
    cursor:"pointer", letterSpacing:0.3, fontFamily:F,
    boxShadow:`0 3px 12px ${bg}55`
  }),
  ghostBtn: {
    width:"100%", marginTop:10, padding:"15px",
    background:"transparent", border:`1.5px solid ${C.border}`,
    borderRadius:12, fontSize:16, color:C.muted, cursor:"pointer", fontFamily:F
  },
  metaGrid: { display:"grid", gridTemplateColumns:"1fr 1fr", gap:10, marginBottom:18 },
  metaCell: { background:"#F7F7F7", borderRadius:11, padding:"10px 14px" },
  metaLabel: { fontSize:11, color:C.muted, fontWeight:700, textTransform:"uppercase", letterSpacing:0.5 },
  metaVal: { fontWeight:800, fontSize:17, color:C.dark, marginTop:2 },
  invColHd: { fontSize:11, color:C.muted, textAlign:"center", fontWeight:800, textTransform:"uppercase", letterSpacing:0.5 },
  invRow: (i) => ({
    display:"grid", gridTemplateColumns:"1fr 72px 60px 60px 68px",
    gap:4, padding:"13px 16px",
    background: i%2===0 ? C.white : C.cream,
    borderBottom:`1px solid ${C.border}`, alignItems:"center"
  }),
  adjBtn: (bg) => ({
    width:28, height:28, borderRadius:7, background:bg, color:C.white,
    border:"none", fontSize:17, fontWeight:900, cursor:"pointer",
    display:"flex", alignItems:"center", justifyContent:"center",
    lineHeight:1, padding:0, fontFamily:F
  }),
  netChip: (val) => ({
    textAlign:"center", fontSize:15, fontWeight:900,
    color: val<0 ? C.red : val>0 ? C.green : C.mid,
    background: val<0 ? C.redLight : val>0 ? C.greenLight : "#F0F0F0",
    borderRadius:9, padding:"5px 0"
  }),
  card: { background:C.white, border:`1.5px solid ${C.border}`, borderRadius:14, padding:18, marginBottom:16 },
  cardTitle: { margin:"0 0 14px", fontSize:17, fontWeight:900, color:C.dark },
  label: { display:"block", fontSize:12, fontWeight:800, color:C.muted, marginBottom:5, textTransform:"uppercase", letterSpacing:0.5 },
  input: {
    width:"100%", padding:"13px 14px", fontSize:15, borderRadius:11,
    border:`1.5px solid ${C.border}`, background:C.cream,
    boxSizing:"border-box", outline:"none", fontFamily:F
  },
  toast: (color) => ({
    position:"fixed", bottom:32, left:"50%", transform:"translateX(-50%)",
    background:color, color:C.white, padding:"14px 28px",
    borderRadius:40, fontSize:16, fontWeight:800,
    boxShadow:"0 4px 20px rgba(0,0,0,0.25)", zIndex:9999, whiteSpace:"nowrap",
    fontFamily:F, pointerEvents:"none"
  }),
  statBox: (color) => ({
    flex:1, background:C.white, border:`1.5px solid ${C.border}`,
    borderRadius:13, padding:"13px 8px", textAlign:"center"
  }),
}

// ─── Toast Component ─────────────────────────────────────────────────
function Toast({ msg, color }) {
  return <div style={css.toast(color || C.green)}>{msg}</div>
}

// ─── Stat boxes on home ──────────────────────────────────────────────
function StatBox({ label, value, color }) {
  return (
    <div style={css.statBox(color)}>
      <div style={{ fontSize:26, fontWeight:900, color: color || C.dark }}>{value}</div>
      <div style={{ fontSize:11, color:C.muted, marginTop:2, fontWeight:600 }}>{label}</div>
    </div>
  )
}

// ─── Main App ────────────────────────────────────────────────────────
export default function BeeApp() {
  const [view, setView]         = useState("home")
  const [orders, setOrders]     = useState([])
  const [inv, setInv]           = useState(defaultInv())
  const [loading, setLoading]   = useState(true)
  const [search, setSearch]     = useState("")
  const [picked, setPicked]     = useState(null)
  const [day, setDay]           = useState("Day 1")
  const [notice, setNotice]     = useState(null)
  const [invFilter, setInvFilter] = useState("All")
  const [form, setForm]         = useState({
    name:"", phone:"", day:"Day 1", type:"Package",
    size:"3 lb", breed:"Saskatraz", queen:"Marked", qty:1, paid:"N"
  })

  // ── Storage ──────────────────────────────────────────────────────
  const load = useCallback(async () => {
    try { const r = await window.storage.get(OK, true); if(r) setOrders(JSON.parse(r.value)) } catch{}
    try { const r = await window.storage.get(IK, true); if(r) setInv(JSON.parse(r.value))   } catch{}
    setLoading(false)
  }, [])

  useEffect(() => { load() }, [load])

  // Auto-refresh check-in station every 12s
  useEffect(() => {
    if (view !== "checkin") return
    const t = setInterval(load, 12000)
    return () => clearInterval(t)
  }, [view, load])

  const saveOrders = async (o) => {
    setOrders(o)
    try { await window.storage.set(OK, JSON.stringify(o), true) } catch(e) { console.error(e) }
  }
  const saveInv = async (i) => {
    setInv(i)
    try { await window.storage.set(IK, JSON.stringify(i), true) } catch(e) { console.error(e) }
  }

  const pop = (msg, color) => {
    setNotice({ msg, color: color || C.green })
    setTimeout(() => setNotice(null), 2600)
  }

  // ── Actions ──────────────────────────────────────────────────────
  const checkIn = async (id) => {
    const updated = orders.map(o =>
      o.id === id ? { ...o, checkedIn:true, checkedInAt: new Date().toLocaleTimeString([], {hour:"2-digit",minute:"2-digit"}) } : o
    )
    await saveOrders(updated)
    setPicked(null)
    pop("✅ Checked in!")
  }

  const addOrder = async () => {
    if (!form.name.trim()) { pop("Enter a customer name", C.red); return }
    const o = { ...form, id: Date.now().toString(), checkedIn:false, checkedInAt:null }
    await saveOrders([...orders, o])
    pop("Order added!")
    setForm(f => ({ ...f, name:"", phone:"" }))
  }

  const adjustInv = async (key, delta) => {
    const newInv = { ...inv, [key]: Math.max(0, (inv[key]||0) + delta) }
    await saveInv(newInv)
  }

  // ── Derived ──────────────────────────────────────────────────────
  const getStats = (type, size, breed, queen, dayLabel) => {
    const k = pKey(type, size, breed, queen, dayLabel)
    const stock    = inv[k] || 0
    const ordered  = orders.filter(o => o.day===dayLabel && o.type===type && o.size===size && o.breed===breed && o.queen===queen).reduce((s,o)=>s+(parseInt(o.qty)||1),0)
    const done     = orders.filter(o => o.day===dayLabel && o.type===type && o.size===size && o.breed===breed && o.queen===queen && o.checkedIn).reduce((s,o)=>s+(parseInt(o.qty)||1),0)
    const pending  = ordered - done
    const currStock= stock - done
    const net      = currStock - pending
    return { k, stock, ordered, done, pending, currStock, net }
  }

  if (loading) return (
    <div style={{ display:"flex", alignItems:"center", justifyContent:"center", height:"100vh", background:C.cream, fontFamily:F }}>
      <div style={{ textAlign:"center" }}>
        <div style={{ fontSize:56, marginBottom:12 }}>🐝</div>
        <div style={{ color:C.muted, fontWeight:700 }}>Loading…</div>
      </div>
    </div>
  )

  // ════════════════════════════════════════════════════════════════
  // HOME
  // ════════════════════════════════════════════════════════════════
  if (view === "home") {
    const total = orders.length
    const done  = orders.filter(o=>o.checkedIn).length
    const pend  = total - done

    return (
      <div style={css.page}>
        {/* Hero */}
        <div style={{ background:`linear-gradient(160deg, ${C.honey} 0%, ${C.honeyDark} 100%)`, padding:"36px 24px 28px", textAlign:"center" }}>
          <div style={{ fontSize:52, marginBottom:8 }}>🐝</div>
          <h1 style={{ color:C.white, fontSize:30, fontWeight:900, margin:0, fontFamily:F, letterSpacing:-0.5 }}>Bee Delivery Day</h1>
          <p style={{ color:"rgba(255,255,255,0.8)", margin:"6px 0 0", fontSize:15, fontWeight:600 }}>Select your station below</p>
        </div>

        {/* Stats */}
        <div style={{ display:"flex", gap:12, padding:"18px 18px 4px" }}>
          <StatBox label="Total Orders" value={total} color={C.dark}/>
          <StatBox label="Checked In"  value={done}  color={C.green}/>
          <StatBox label="Pending"     value={pend}  color={pend>0 ? C.orange : C.green}/>
        </div>

        {/* Station buttons */}
        <div style={{ padding:"16px 18px", display:"flex", flexDirection:"column", gap:14 }}>
          {[
            { label:"Station 1 — Check-In", sub:"Search customer · Confirm order · Post-it label", icon:"📋", bg:C.honey, view:"checkin" },
            { label:"Station 2 — Inventory", sub:"Live stock · Update counts · Track shortfalls", icon:"📦", bg:C.green, view:"inventory" },
            { label:"Admin — Setup", sub:"Add orders · Set starting inventory · Reset", icon:"⚙️", bg:C.blue, view:"admin" },
          ].map(s => (
            <button key={s.view} onClick={() => setView(s.view)} style={{
              display:"flex", alignItems:"center", gap:18,
              background:s.bg, color:C.white, border:"none", borderRadius:18,
              padding:"20px 22px", cursor:"pointer", textAlign:"left",
              boxShadow:`0 3px 14px ${s.bg}55`, fontFamily:F,
              transition:"transform 0.1s"
            }}>
              <span style={{ fontSize:34, lineHeight:1 }}>{s.icon}</span>
              <div>
                <div style={{ fontSize:19, fontWeight:900 }}>{s.label}</div>
                <div style={{ fontSize:13, opacity:0.82, marginTop:3, fontWeight:600 }}>{s.sub}</div>
              </div>
            </button>
          ))}
        </div>

        <div style={{ padding:"4px 18px", textAlign:"center" }}>
          <p style={{ fontSize:11, color:C.muted, margin:0 }}>Data is shared live across all iPads · Shared Storage enabled</p>
        </div>
      </div>
    )
  }

  // ════════════════════════════════════════════════════════════════
  // CHECK-IN  (Station 1)
  // ════════════════════════════════════════════════════════════════
  if (view === "checkin") {
    const display = search.trim()
      ? orders.filter(o => o.name.toLowerCase().includes(search.toLowerCase()) || (o.phone||"").includes(search))
      : orders.filter(o => o.day === day)

    const dayPending = orders.filter(o=>o.day===day && !o.checkedIn).length
    const dayDone    = orders.filter(o=>o.day===day && o.checkedIn).length

    return (
      <div style={css.page}>
        {/* Header */}
        <div style={css.header(C.honey)}>
          <div style={css.headerRow}>
            <button onClick={()=>setView("home")} style={css.backBtn}>← Home</button>
            <div>
              <div style={css.headerTitle}>📋 Station 1 · Check-In</div>
              <div style={css.headerSub}>Auto-refresh every 12s · {dayDone} in · {dayPending} pending</div>
            </div>
            <div style={{ width:68 }}/>
          </div>
          {/* Day tabs */}
          <div style={css.dayTabs}>
            {DAYS.map(d=>(
              <button key={d} onClick={()=>{ setDay(d); setSearch("") }} style={css.dayTab(day===d && !search, C.honey)}>{d}</button>
            ))}
          </div>
          {/* Search */}
          <div style={css.searchWrap}>
            <input
              value={search}
              onChange={e=>setSearch(e.target.value)}
              placeholder="🔍  Search by name or phone…"
              style={css.searchInput}
            />
          </div>
        </div>

        {/* Order list */}
        <div style={css.scrollArea}>
          {search && (
            <div style={{ fontSize:13, color:C.muted, marginBottom:10 }}>
              Searching all days — {display.length} result{display.length!==1?"s":""}
            </div>
          )}
          {display.length === 0 && (
            <div style={{ textAlign:"center", color:C.muted, marginTop:52 }}>
              <div style={{ fontSize:36, marginBottom:10 }}>🤷</div>
              <div style={{ fontWeight:700, fontSize:16 }}>No orders found</div>
            </div>
          )}
          {display.map(order => (
            <button key={order.id} onClick={()=>setPicked(order)} style={css.orderCard(order.checkedIn)}>
              <div style={{ display:"flex", justifyContent:"space-between", alignItems:"flex-start" }}>
                <div style={{ flex:1, minWidth:0, paddingRight:10 }}>
                  <div style={css.orderName}>{order.name}</div>
                  {order.phone && <div style={css.orderPhone}>{order.phone}</div>}
                  <div style={css.orderDetail}>
                    {order.type === "Package" ? `📦 ${order.size} Package` : "🍯 Nuc"} · {order.breed} · {order.queen} queen
                    {parseInt(order.qty)>1 && <span style={{ color:C.honey, fontWeight:800 }}> ×{order.qty}</span>}
                  </div>
                </div>
                <div style={{ textAlign:"right", flexShrink:0 }}>
                  {order.checkedIn
                    ? <span style={css.badge(C.green, C.greenLight)}>✓ In</span>
                    : <span style={css.badge(C.honey, C.honeyLight)}>Pending</span>
                  }
                  <div style={{ fontSize:11, color:C.muted, marginTop:5 }}>{order.day}</div>
                </div>
              </div>
            </button>
          ))}
        </div>

        {/* Order detail bottom sheet */}
        {picked && (
          <div style={css.overlay} onClick={()=>setPicked(null)}>
            <div style={css.sheet} onClick={e=>e.stopPropagation()}>
              {/* Name + contact */}
              <div style={{ textAlign:"center", marginBottom:18 }}>
                <div style={{ fontSize:11, color:C.muted, textTransform:"uppercase", letterSpacing:1, fontWeight:700 }}>Order Confirmation</div>
                <div style={{ fontSize:28, fontWeight:900, color:C.dark, marginTop:4 }}>{picked.name}</div>
                {picked.phone && <div style={{ color:C.muted, marginTop:3, fontSize:14 }}>{picked.phone}</div>}
              </div>

              {/* Post-it preview */}
              <div style={css.postIt}>
                <div style={css.postItLabel}>📌 Post-it Note</div>
                <div style={css.postItText}>
                  {picked.type==="Package" ? `📦 ${picked.size} Package` : "🍯 Nuc"}<br/>
                  {picked.breed}<br/>
                  {picked.queen} Queen
                  {parseInt(picked.qty)>1 && <><br/>Qty: {picked.qty}</>}
                </div>
              </div>

              {/* Meta */}
              <div style={css.metaGrid}>
                {[["Delivery Day", picked.day], ["Paid", picked.paid==="Y" ? "✅ Yes" : "⚠️ No"]].map(([k,v])=>(
                  <div key={k} style={css.metaCell}>
                    <div style={css.metaLabel}>{k}</div>
                    <div style={css.metaVal}>{v}</div>
                  </div>
                ))}
              </div>

              {picked.checkedIn ? (
                <div style={{ background:C.greenLight, borderRadius:14, padding:"16px", textAlign:"center", marginBottom:10 }}>
                  <div style={{ color:C.green, fontWeight:900, fontSize:18 }}>✅ Already Checked In</div>
                  <div style={{ color:C.green, fontSize:14, marginTop:3 }}>at {picked.checkedInAt}</div>
                </div>
              ) : (
                <button onClick={()=>checkIn(picked.id)} style={css.bigBtn(C.green)}>
                  ✓  CONFIRM CHECK-IN
                </button>
              )}
              <button onClick={()=>setPicked(null)} style={css.ghostBtn}>Cancel</button>
            </div>
          </div>
        )}
        {notice && <Toast msg={notice.msg} color={notice.color}/>}
      </div>
    )
  }

  // ════════════════════════════════════════════════════════════════
  // INVENTORY  (Station 2)
  // ════════════════════════════════════════════════════════════════
  if (view === "inventory") {
    const allRows = []
    SIZES.forEach(size => BREEDS.forEach(breed => QUEENS.forEach(queen => {
      allRows.push({ type:"Package", size, breed, queen, ...getStats("Package", size, breed, queen, day) })
    })))
    BREEDS.forEach(breed => QUEENS.forEach(queen => {
      allRows.push({ type:"Nuc", size:"N/A", breed, queen, ...getStats("Nuc","N/A",breed,queen,day) })
    }))

    const filtered = invFilter==="All" ? allRows
      : invFilter==="Packages" ? allRows.filter(r=>r.type==="Package")
      : allRows.filter(r=>r.type==="Nuc")

    const shortfalls = filtered.filter(r=>r.net<0).length

    return (
      <div style={css.page}>
        {/* Header */}
        <div style={css.header(C.green)}>
          <div style={css.headerRow}>
            <button onClick={()=>setView("home")} style={css.backBtn}>← Home</button>
            <div>
              <div style={css.headerTitle}>📦 Station 2 · Inventory</div>
              {shortfalls>0
                ? <div style={{ ...css.headerSub, color:"#FFD580" }}>⚠️ {shortfalls} shortfall{shortfalls!==1?"s":""}</div>
                : <div style={css.headerSub}>All clear ✓</div>
              }
            </div>
            <div style={{ width:68 }}/>
          </div>
          {/* Day tabs */}
          <div style={css.dayTabs}>
            {DAYS.map(d=>(
              <button key={d} onClick={()=>setDay(d)} style={css.dayTab(day===d, C.green)}>{d}</button>
            ))}
          </div>
          {/* Type filter */}
          <div style={{ display:"flex", gap:8, marginTop:9 }}>
            {["All","Packages","Nucs"].map(f=>(
              <button key={f} onClick={()=>setInvFilter(f)} style={{
                padding:"7px 16px", borderRadius:8, border:"none", cursor:"pointer",
                background: invFilter===f ? C.white : "rgba(255,255,255,0.22)",
                color: invFilter===f ? C.green : C.white,
                fontWeight:800, fontSize:13, fontFamily:F
              }}>{f}</button>
            ))}
          </div>
        </div>

        {/* Column headers */}
        <div style={{ display:"grid", gridTemplateColumns:"1fr 72px 60px 60px 68px", gap:4, padding:"9px 16px 7px", background:"#F4F0E8", borderBottom:`1px solid ${C.border}`, flexShrink:0 }}>
          {["Product","Stock","Ord","Pend","Net"].map((h,i)=>(
            <div key={h} style={{ ...css.invColHd, textAlign: i===0?"left":"center" }}>{h}</div>
          ))}
        </div>

        {/* Rows */}
        <div style={{ flex:1, overflowY:"auto" }}>
          {filtered.map((row,i)=>(
            <div key={row.k} style={css.invRow(i)}>
              {/* Product label */}
              <div>
                <div style={{ fontWeight:800, fontSize:14, color:C.dark }}>
                  {row.type==="Package" ? `📦 ${row.size}` : "🍯 Nuc"}
                </div>
                <div style={{ fontSize:12, color:C.mid, marginTop:1 }}>{row.breed} · {row.queen}</div>
              </div>
              {/* Stock +/- */}
              <div style={{ display:"flex", flexDirection:"column", alignItems:"center", gap:3 }}>
                <button onClick={()=>adjustInv(row.k,1)} style={css.adjBtn(C.green)}>+</button>
                <div style={{ fontSize:17, fontWeight:900, color:C.blue, minWidth:28, textAlign:"center" }}>{row.stock}</div>
                <button onClick={()=>adjustInv(row.k,-1)} style={css.adjBtn(C.red)}>−</button>
              </div>
              {/* Ordered */}
              <div style={{ textAlign:"center", fontSize:15, fontWeight:700, color:C.mid }}>{row.ordered}</div>
              {/* Pending */}
              <div style={{ textAlign:"center", fontSize:15, fontWeight:700, color: row.pending>0 ? C.orange : C.muted }}>{row.pending}</div>
              {/* Net */}
              <div style={css.netChip(row.net)}>{row.net>0?`+${row.net}`:row.net}</div>
            </div>
          ))}
        </div>

        {/* Legend */}
        <div style={{ padding:"9px 16px", background:"#F4F0E8", borderTop:`1px solid ${C.border}`, display:"flex", gap:14, flexWrap:"wrap", flexShrink:0 }}>
          {[["Stock","tap +/− to adjust",C.blue],["Ord","total orders",C.mid],["Pend","not yet collected",C.orange],["Net","stock minus pending",C.green]].map(([k,v,c])=>(
            <div key={k} style={{ fontSize:11, color:C.muted }}>
              <span style={{ color:c, fontWeight:800 }}>{k}</span> = {v}
            </div>
          ))}
        </div>
        {notice && <Toast msg={notice.msg} color={notice.color}/>}
      </div>
    )
  }

  // ════════════════════════════════════════════════════════════════
  // ADMIN
  // ════════════════════════════════════════════════════════════════
  if (view === "admin") {
    return (
      <div style={css.page}>
        <div style={css.header(C.blue)}>
          <div style={css.headerRow}>
            <button onClick={()=>setView("home")} style={css.backBtn}>← Home</button>
            <div style={css.headerTitle}>⚙️ Admin Setup</div>
            <div style={{ width:68 }}/>
          </div>
        </div>

        <div style={css.scrollArea}>
          {/* Add order */}
          <div style={css.card}>
            <h3 style={css.cardTitle}>Add Order</h3>
            {[{label:"Customer Name *",key:"name",type:"text"},{label:"Phone / Email",key:"phone",type:"text"}].map(f=>(
              <div key={f.key} style={{ marginBottom:13 }}>
                <label style={css.label}>{f.label}</label>
                <input value={form[f.key]} onChange={e=>setForm(p=>({...p,[f.key]:e.target.value}))} style={css.input} type={f.type} />
              </div>
            ))}
            {[
              {label:"Delivery Day",key:"day",opts:DAYS},
              {label:"Product Type",key:"type",opts:["Package","Nuc"]},
              {label:"Package Size",key:"size",opts:["3 lb","4 lb","N/A"]},
              {label:"Breed",key:"breed",opts:BREEDS},
              {label:"Queen",key:"queen",opts:QUEENS},
              {label:"Qty",key:"qty",opts:["1","2","3","4","5"]},
              {label:"Paid?",key:"paid",opts:["Y","N"]},
            ].map(f=>(
              <div key={f.key} style={{ marginBottom:13 }}>
                <label style={css.label}>{f.label}</label>
                <select value={form[f.key]} onChange={e=>setForm(p=>({...p,[f.key]:e.target.value}))} style={css.input}>
                  {f.opts.map(o=><option key={o} value={o}>{o}</option>)}
                </select>
              </div>
            ))}
            <button onClick={addOrder} style={{ ...css.bigBtn(C.blue), marginTop:4 }}>+ Add Order</button>
          </div>

          {/* Order list */}
          <div style={css.card}>
            <h3 style={css.cardTitle}>All Orders ({orders.length})</h3>
            {orders.length===0 && <p style={{ color:C.muted, fontSize:14 }}>No orders yet.</p>}
            {[...orders].reverse().map(o=>(
              <div key={o.id} style={{
                padding:"11px 14px", marginBottom:9, borderRadius:11,
                background: o.checkedIn ? C.greenLight : "#F7F7F7",
                border:`1.5px solid ${o.checkedIn ? C.green : C.border}`
              }}>
                <div style={{ display:"flex", justifyContent:"space-between" }}>
                  <span style={{ fontWeight:800, fontSize:15 }}>{o.name}</span>
                  <span style={{ fontSize:12, color:C.muted }}>{o.day}</span>
                </div>
                <div style={{ fontSize:13, color:C.mid, marginTop:3 }}>
                  {o.type==="Package" ? `📦 ${o.size}` : "🍯 Nuc"} · {o.breed} · {o.queen} queen{parseInt(o.qty)>1?` ×${o.qty}`:""}
                </div>
                <div style={{ fontSize:12, marginTop:3, color: o.checkedIn ? C.green : C.muted }}>
                  {o.checkedIn ? `✅ Checked in at ${o.checkedInAt}` : "⏳ Pending"}
                  {o.paid==="N" && !o.checkedIn && <span style={{ color:C.red, marginLeft:8 }}>⚠️ Unpaid</span>}
                </div>
              </div>
            ))}
          </div>

          {/* Inventory quick-set */}
          <div style={css.card}>
            <h3 style={css.cardTitle}>Quick Inventory Set</h3>
            <p style={{ fontSize:13, color:C.muted, marginTop:-8, marginBottom:14 }}>Use Station 2 for +/− adjustments during the day. Use this to set bulk starting values.</p>
            {DAYS.map(d => (
              <div key={d} style={{ marginBottom:16 }}>
                <div style={{ fontWeight:800, fontSize:14, marginBottom:8, color:C.dark }}>{d}</div>
                {SIZES.flatMap(size => BREEDS.flatMap(breed => QUEENS.map(queen => {
                  const k = pKey("Package", size, breed, queen, d)
                  return (
                    <div key={k} style={{ display:"flex", alignItems:"center", justifyContent:"space-between", marginBottom:7, gap:10 }}>
                      <span style={{ fontSize:13, color:C.mid, flex:1 }}>📦 {size} · {breed} · {queen}</span>
                      <input type="number" min={0} value={inv[k]||0}
                        onChange={async e => {
                          const newInv = { ...inv, [k]: Math.max(0, parseInt(e.target.value)||0) }
                          await saveInv(newInv)
                        }}
                        style={{ width:60, padding:"7px 8px", fontSize:15, fontWeight:800, borderRadius:8, border:`1.5px solid ${C.border}`, textAlign:"center", fontFamily:F }}
                      />
                    </div>
                  )
                })))}
                {BREEDS.flatMap(breed => QUEENS.map(queen => {
                  const k = pKey("Nuc", "N/A", breed, queen, d)
                  return (
                    <div key={k} style={{ display:"flex", alignItems:"center", justifyContent:"space-between", marginBottom:7, gap:10 }}>
                      <span style={{ fontSize:13, color:C.mid, flex:1 }}>🍯 Nuc · {breed} · {queen}</span>
                      <input type="number" min={0} value={inv[k]||0}
                        onChange={async e => {
                          const newInv = { ...inv, [k]: Math.max(0, parseInt(e.target.value)||0) }
                          await saveInv(newInv)
                        }}
                        style={{ width:60, padding:"7px 8px", fontSize:15, fontWeight:800, borderRadius:8, border:`1.5px solid ${C.border}`, textAlign:"center", fontFamily:F }}
                      />
                    </div>
                  )
                }))}
              </div>
            ))}
          </div>

          {/* Reset */}
          <div style={{ ...css.card, border:`1.5px solid ${C.redLight}`, marginBottom:32 }}>
            <h3 style={{ ...css.cardTitle, color:C.red }}>⚠️ Danger Zone</h3>
            <button onClick={async ()=>{
              if(!window.confirm("Reset ALL orders and inventory? This cannot be undone.")) return
              await saveOrders([])
              await saveInv(defaultInv())
              pop("All data reset", C.red)
            }} style={css.bigBtn(C.red)}>
              Reset All Data
            </button>
          </div>
        </div>
        {notice && <Toast msg={notice.msg} color={notice.color}/>}
      </div>
    )
  }

  return null
}