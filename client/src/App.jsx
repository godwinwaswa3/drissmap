import { useCallback, useEffect, useState } from 'react'
import axios from 'axios'
import {
  ArrowRight, Bath, BedDouble, Building2, CheckCircle2,
  Heart, Home, KeyRound, MapPin, Menu,
  Search, ShieldCheck, SlidersHorizontal, X
} from 'lucide-react'
import './App.css'

const API = '/api'
const CURRENT_YEAR = new Date().getFullYear()

const categories = [
  { label: 'All homes', value: '' },
  { label: 'Apartments', value: 'Apartment' },
  { label: 'Houses', value: 'House' },
  { label: 'Bedsitters', value: 'Bedsitter' },
  { label: 'Townhouses', value: 'Townhouse' },
]

function formatPrice(price, currency = 'KES') {
  const amount = Number(price || 0)
  return `${currency} ${new Intl.NumberFormat('en-KE', {
    maximumFractionDigits: 0,
  }).format(amount)}`
}

function PropertyCard({ property }) {
  const [saved, setSaved] = useState(false)
  const image = property.primary_image || property.image_url ||
    property.primary_image_url

  return (
    <article className="property-card">
      <div className="property-image">
        {image ? (
          <img src={image} alt={property.title} loading="lazy" />
        ) : (
          <div className="image-placeholder">
            <Building2 size={38} strokeWidth={1.3} />
            <span>Property photo</span>
          </div>
        )}
        <span className="property-badge">
          {property.listing_type === 'sale' ? 'For sale' : 'For rent'}
        </span>
        <button
          className={`save-button ${saved ? 'is-saved' : ''}`}
          onClick={() => setSaved(!saved)}
          aria-label={saved ? 'Remove from saved' : 'Save property'}
        >
          <Heart size={18} fill={saved ? 'currentColor' : 'none'} />
        </button>
      </div>

      <div className="property-info">
        <div className="property-location">
          <MapPin size={14} />
          {property.neighborhood || property.town}, {property.county}
        </div>
        <h3>{property.title}</h3>
        <div className="property-features">
          <span><BedDouble size={16} /> {property.bedrooms || 0} beds</span>
          <span><Bath size={16} /> {property.bathrooms || 0} baths</span>
          {property.area_sqm && <span>{property.area_sqm} m²</span>}
        </div>
        <div className="property-bottom">
          <div className="property-price">
            <strong>{formatPrice(property.price, property.currency)}</strong>
            {property.listing_type === 'rent' && <small>/ month</small>}
          </div>
          <button className="view-property" aria-label="View property">
            <ArrowRight size={18} />
          </button>
        </div>
      </div>
    </article>
  )
}

function App() {
  const [listingType, setListingType] = useState('rent')
  const [category, setCategory] = useState('')
  const [location, setLocation] = useState('')
  const [propertyType, setPropertyType] = useState('')
  const [maxPrice, setMaxPrice] = useState('')
  const [properties, setProperties] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [menuOpen, setMenuOpen] = useState(false)

  const loadProperties = useCallback(async (filters = {}, signal) => {
    try {
      const response = await axios.get(`${API}/properties`, {
        signal,
        params: {
          listing_type: listingType,
          ...(filters.location ? { town: filters.location } : {}),
          ...(filters.propertyType ? { property_type: filters.propertyType } : {}),
          ...(filters.maxPrice ? { max_price: filters.maxPrice } : {}),
        },
      })

      const result = response.data
      const rows = Array.isArray(result)
        ? result
        : result.properties || result.data || result.items || []

      setProperties(rows)
      setError('')
    } catch (err) {
      if (axios.isCancel(err)) return
      setProperties([])
      setError('We could not load properties. Please check your connection and try again.')
    } finally {
      if (!signal?.aborted) setLoading(false)
    }
  }, [listingType])

  useEffect(() => {
    const controller = new AbortController()

    const fetchInitialProperties = async () => {
      try {
        const response = await axios.get(`${API}/properties`, {
          signal: controller.signal,
          params: { listing_type: listingType },
        })

        const result = response.data
        const rows = Array.isArray(result)
          ? result
          : result.properties || result.data || result.items || []

        setProperties(rows)
        setError('')
      } catch (err) {
        if (!axios.isCancel(err)) {
          setProperties([])
          setError('We could not load properties. Please check your connection and try again.')
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false)
      }
    }

    fetchInitialProperties()
    return () => controller.abort()
  }, [listingType])

  const searchProperties = (event) => {
    event.preventDefault()
    setLoading(true)
    setError('')
    loadProperties({
      location: location.trim(),
      propertyType: propertyType || category,
      maxPrice,
    })
  }

  const changeListingType = (type) => {
    setLoading(true)
    setError('')
    setListingType(type)
    setCategory('')
    setPropertyType('')
  }

  return (
    <div className="app-shell">
      <header className="site-header">
        <a className="brand" href="/" aria-label="DrissMap home">
          <span className="brand-mark"><Home size={21} strokeWidth={2.5} /></span>
          <span>driss<span className="brand-accent">map</span><small>FIND YOUR PLACE</small></span>
        </a>

        <nav className={`main-nav ${menuOpen ? 'nav-open' : ''}`}>
          <a className="nav-link active" href="#discover" onClick={() => setMenuOpen(false)}>Explore homes</a>
          <a className="nav-link" href="#how-it-works" onClick={() => setMenuOpen(false)}>How it works</a>
          <a className="nav-link" href="#about" onClick={() => setMenuOpen(false)}>About us</a>
          <div className="mobile-nav-actions">
            <button className="button button-outline">Log in</button>
            <button className="button button-dark">Create account</button>
          </div>
        </nav>

        <div className="header-actions">
          <button className="button button-text">Log in</button>
          <button className="button button-dark header-cta">
            List your property <ArrowRight size={16} />
          </button>
        </div>

        <button
          className="menu-toggle"
          onClick={() => setMenuOpen(!menuOpen)}
          aria-label="Toggle navigation"
        >
          {menuOpen ? <X /> : <Menu />}
        </button>
      </header>

      <main>
        <section className="hero-section">
          <div className="hero-copy">
            <div className="eyebrow"><span /> KENYA'S HOME DISCOVERY PLATFORM</div>
            <h1>Find a place<br />to <span>call home.</span></h1>
            <p className="hero-description">
              Your next home is closer than you think. Discover places
              you'll love, in neighbourhoods you'll love even more.
            </p>

            <div className="hero-proof">
              <div className="proof-icon"><ShieldCheck size={19} /></div>
              <div><strong>Search with confidence</strong><small>A better way to discover your next home.</small></div>
            </div>
          </div>

          <div className="hero-visual">
            <div className="visual-orbit orbit-one" />
            <div className="visual-orbit orbit-two" />
            <div className="visual-building">
              <div className="building-roof" />
              <div className="building-body">
                <div className="building-windows">
                  {Array.from({ length: 12 }, (_, i) => <span key={i} />)}
                </div>
                <div className="building-door" />
              </div>
              <div className="building-base" />
            </div>
            <div className="floating-note note-top">
              <span className="note-icon"><MapPin size={17} /></span>
              <div><strong>Find your neighbourhood</strong><small>Explore places across Kenya</small></div>
            </div>
            <div className="floating-note note-bottom">
              <span className="note-check"><CheckCircle2 size={18} /></span>
              <div><strong>Your next chapter starts here</strong><small>Discover. Compare. Move in.</small></div>
            </div>
            <span className="visual-dot dot-one" />
            <span className="visual-dot dot-two" />
          </div>

          <div className="hero-bottom-line">
            <span>MADE FOR THE WAY YOU LIVE</span>
            <span className="line" />
            <span>KENYA <span className="kenya-dot">●</span></span>
          </div>
        </section>

        <section className="search-section" id="discover">
          <div className="search-heading">
            <div>
              <span className="section-kicker">THE SEARCH STARTS HERE</span>
              <h2>Let's find your place.</h2>
            </div>
            <span className="search-caption">A few details. A better search.</span>
          </div>

          <div className="search-panel">
            <div className="listing-switch">
              <button
                className={listingType === 'rent' ? 'selected' : ''}
                onClick={() => changeListingType('rent')}
              >For rent</button>
              <button
                className={listingType === 'sale' ? 'selected' : ''}
                onClick={() => changeListingType('sale')}
              >For sale</button>
            </div>

            <form className="search-form" onSubmit={searchProperties}>
              <label className="search-field location-field">
                <span className="field-label"><MapPin size={15} /> LOCATION</span>
                <input
                  value={location}
                  onChange={(e) => setLocation(e.target.value)}
                  placeholder="Town or neighbourhood"
                />
              </label>

              <label className="search-field">
                <span className="field-label"><Home size={15} /> PROPERTY TYPE</span>
                <select value={propertyType} onChange={(e) => setPropertyType(e.target.value)}>
                  <option value="">Any property</option>
                  <option value="Apartment">Apartment</option>
                  <option value="House">House</option>
                  <option value="Bedsitter">Bedsitter</option>
                  <option value="Townhouse">Townhouse</option>
                  <option value="Studio">Studio</option>
                </select>
              </label>

              <label className="search-field">
                <span className="field-label"><SlidersHorizontal size={15} /> MAX BUDGET (KES)</span>
                <input
                  type="number"
                  min="0"
                  value={maxPrice}
                  onChange={(e) => setMaxPrice(e.target.value)}
                  placeholder="Any budget"
                />
              </label>

              <button className="search-submit" type="submit">
                <Search size={18} /> <span>Search homes</span>
              </button>
            </form>
          </div>
        </section>

        <section className="listings-section">
          <div className="listings-heading">
            <div>
              <span className="section-kicker">EXPLORE THE POSSIBILITIES</span>
              <h2>Places worth discovering<span>.</span></h2>
              <p>Find a space that fits your life and your budget.</p>
            </div>
            <button className="view-all" onClick={() => {
              setLocation('')
              setPropertyType('')
              setMaxPrice('')
              setCategory('')
              loadProperties()
            }}>
              Clear filters <X size={15} />
            </button>
          </div>

          <div className="category-row">
            {categories.map((item) => (
              <button
                key={item.label}
                className={`category-chip ${(category === item.value) ? 'active' : ''}`}
                onClick={() => {
                  setCategory(item.value)
                  setPropertyType(item.value)
                  loadProperties({
                    location,
                    propertyType: item.value,
                    maxPrice,
                  })
                }}
              >
                {item.label}
              </button>
            ))}
            <span className="results-label">
              {loading ? 'Finding homes…' : `${properties.length} ${properties.length === 1 ? 'property' : 'properties'}`}
            </span>
          </div>

          {error && (
            <div className="status-message error-message">
              {error}
              <button onClick={() => loadProperties()}>Try again</button>
            </div>
          )}

          {loading ? (
            <div className="property-grid">
              {[1, 2, 3].map((item) => <div className="property-skeleton" key={item} />)}
            </div>
          ) : properties.length > 0 ? (
            <div className="property-grid">
              {properties.map((property) => (
                <PropertyCard key={property.id} property={property} />
              ))}
            </div>
          ) : !error ? (
            <div className="empty-state">
              <div className="empty-icon"><Building2 size={29} /></div>
              <span className="section-kicker">YOUR NEXT HOME IS OUT THERE</span>
              <h3>No listings just yet.</h3>
              <p>We're getting the neighbourhood ready. Check back soon for new homes and properties.</p>
              <button className="button button-dark" onClick={() => {
                setLocation('')
                setPropertyType('')
                setMaxPrice('')
                setCategory('')
                loadProperties()
              }}>Explore all homes <ArrowRight size={16} /></button>
            </div>
          ) : null}
        </section>

        <section className="landlord-banner" id="how-it-works">
          <div className="landlord-icon"><KeyRound size={26} /></div>
          <div>
            <span className="section-kicker">HAVE A PROPERTY?</span>
            <h2>Good homes deserve great tenants.</h2>
            <p>Put your property in front of people looking for their next home.</p>
          </div>
          <button className="button button-light">
            List your property <ArrowRight size={17} />
          </button>
        </section>

        <section className="trust-section" id="about">
          <div><ShieldCheck size={21} /><strong>Search with clarity</strong><span>Useful details to help you compare.</span></div>
          <div><MapPin size={21} /><strong>Explore locations</strong><span>Discover homes around Kenya.</span></div>
          <div><Heart size={21} /><strong>Find your fit</strong><span>Make room for what matters.</span></div>
        </section>
      </main>

      <footer className="site-footer">
        <a className="brand footer-brand" href="/">
          <span className="brand-mark"><Home size={19} /></span>
          <span>driss<span className="brand-accent">map</span><small>FIND YOUR PLACE</small></span>
        </a>
        <span>© {CURRENT_YEAR} DrissMap. Find your place.</span>
        <span>Made for Kenya <span className="kenya-dot">●</span></span>
      </footer>
    </div>
  )
}

export default App
