import os
import urllib.request

FILES = {
    'rules_and_limits.md': 'https://ati.su/developers/raw/documentation/rules.md',
    'errors_contract.md': 'https://ati.su/developers/raw/documentation/errors.md',
    'auth.md': 'https://ati.su/developers/raw/auth/auth.md',
    'auth_oauth2.md': 'https://ati.su/developers/raw/auth/auth-v2.md',
    'loads_overview.md': 'https://ati.su/developers/raw/api/loads/index.md',
    'loads_published.md': 'https://ati.su/developers/raw/api/loads/published.md',
    'loads_archive.md': 'https://ati.su/developers/raw/api/loads/archive.md',
    'dictionaries_overview.md': 'https://ati.su/developers/raw/api/dictionaries/index.md',
    'dictionaries_geo.md': 'https://ati.su/developers/raw/api/dictionaries/geo.md',
    'dictionaries_cargoes.md': 'https://ati.su/developers/raw/api/dictionaries/cargoes.md',
    'catalogs_firm_search.md': 'https://ati.su/developers/raw/api/catalogs/firm-search.md',
    'firms_api.md': 'https://ati.su/developers/raw/api/firms.md',
    'auctions_api.md': 'https://ati.su/developers/raw/api/auctions.md',
    'orders_deals.md': 'https://ati.su/developers/raw/api/orders/deals.md',
    'billing_api.md': 'https://ati.su/developers/raw/api/billing.md',
    'average_prices.md': 'https://ati.su/developers/raw/paid-api/average_prices.md',
}

target_dir = os.path.join(os.getcwd(), '0xdocs', 'ati_api')
os.makedirs(target_dir, exist_ok=True)

headers = {'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)'}

for filename, url in FILES.items():
    filepath = os.path.join(target_dir, filename)
    print(f"Fetching {filename}...")
    try:
        req = urllib.request.Request(url, headers=headers)
        with urllib.request.urlopen(req, timeout=15) as resp:
            content = resp.read()
            with open(filepath, 'wb') as f:
                f.write(content)
        print(f"Saved {filename} ({len(content)} bytes)")
    except Exception as e:
        print(f"Failed {filename}: {e}")

print("All downloads complete.")
