
const routeElement = document.getElementById("current-route");
const statusElement = document.getElementById("route-status");
const pokemonList = document.getElementById("pokemon-list");
const pokemonCount = document.getElementById("pokemon-count");
const uncaughtFilter = document.getElementById("uncaught-filter");

const pokedexList = document.getElementById("pokedex-list");
const pokedexSearch = document.getElementById("pokedex-search");
const pokedexFilter = document.getElementById("pokedex-filter");
const caughtCount = document.getElementById("caught-count");
const totalCount = document.getElementById("total-count");
const progressFill = document.getElementById("progress-fill");
const progressPercentage = document.getElementById("progress-percentage");
const progressText = document.getElementById("progress-text");
const progressCircle = document.querySelector(".progress-circle");

const liveRouteTab = document.getElementById("live-route-tab");
const pokedexTab = document.getElementById("pokedex-tab");
const liveRouteView = document.getElementById("live-route-view");
const pokedexView = document.getElementById("pokedex-view");

let currentDisplayedRoute = null;
let currentRouteData = null;
let allPokemon = [];
let pokedexLoaded = false;
let routeRequestRunning = false;

// Prevent older route responses from overwriting a recent click.
const pendingCaughtUpdates = new Map();

// --------------------------------------------------
// DESIGN
// --------------------------------------------------

function injectAppStyles() {
    const style = document.createElement("style");

    style.textContent = `
        .pokemon-card {
            overflow: hidden;
            border: 1px solid #30394b;
            border-radius: 14px;
            background: #171e2b;
            margin-bottom: 12px;
            transition: border-color .2s, background .2s;
        }

        .pokemon-card[open] {
            border-color: #526987;
        }

        .pokemon-card[data-caught="true"] {
            border-color: rgba(34,197,94,.55);
            background: #172820;
        }

        .pokemon-summary {
            display: flex;
            align-items: center;
            gap: 16px;
            min-height: 88px;
            padding: 12px 18px;
            cursor: pointer;
            list-style: none;
            user-select: none;
        }

        .pokemon-summary::-webkit-details-marker {
            display: none;
        }

        .pokemon-summary:hover {
            background: rgba(255,255,255,.035);
        }

        .pokemon-card[data-caught="true"] .pokemon-summary:hover {
            background: rgba(34,197,94,.08);
        }

        .pokemon-sprite-container {
            width: 66px;
            flex-shrink: 0;
            display: flex;
            flex-direction: column;
            align-items: center;
            gap: 2px;
        }

        .pokemon-sprite-container .pokemon-sprite {
            width: 58px;
            height: 58px;
            object-fit: contain;
        }

        .pokemon-id {
            font-size: 10px;
            color: #8996aa;
            font-weight: 600;
        }

        .pokemon-name-container {
            min-width: 0;
            flex: 1;
        }

        .pokemon-name {
            display: block;
            color: #f1f5f9;
            font-size: 16px;
            font-weight: 700;
        }

        .pokemon-name-container .pokemon-id {
            display: block;
            margin-top: 4px;
        }

        .pokemon-catch-rate {
            color: #8996aa;
            font-size: 12px;
            white-space: nowrap;
        }

        .caught-indicator {
            width: 30px;
            height: 30px;
            flex-shrink: 0;
            border: 2px solid #596579;
            border-radius: 50%;
            background: transparent;
            color: transparent;
            display: grid;
            place-items: center;
            cursor: pointer;
            padding: 0;
            transition: background .15s, border-color .15s;
        }

        .caught-indicator:hover {
            border-color: #4ade80;
            background: rgba(74,222,128,.12);
        }

        .caught-indicator[aria-checked="true"] {
            background: #16a34a;
            border-color: #16a34a;
            color: white;
        }

        .caught-indicator[aria-checked="true"]::after {
            content: "✓";
            font-size: 17px;
            font-weight: bold;
        }

        .pokemon-expand-icon {
            color: #8996aa;
            font-size: 15px;
            width: 22px;
            text-align: center;
            transition: transform .2s;
        }

        .pokemon-card[open] .pokemon-expand-icon {
            transform: rotate(180deg);
        }

        .encounter-container {
            border-top: 1px solid #30394b;
            padding: 16px 20px;
        }

        .encounter-details {
            padding: 12px;
            margin-bottom: 10px;
            border-radius: 9px;
            background: #202a3a;
        }

        .encounter-details h4 {
            margin: 0 0 10px;
            color: #93c5fd;
        }

        .encounter-row {
            display: flex;
            justify-content: space-between;
            gap: 12px;
            margin: 6px 0;
            color: #cbd5e1;
            font-size: 13px;
        }

        .encounter-row strong {
            color: #8996aa;
        }

        .pokedex-card {
            position: relative;
            border: 1px solid #30394b;
            border-radius: 12px;
            background: #171e2b;
            padding: 14px;
            text-align: center;
            transition: background .2s, border-color .2s;
        }

        .pokedex-card[data-caught="true"] {
            border-color: rgba(34,197,94,.5);
            background: #172820;
        }

        .pokedex-card .pokemon-sprite {
            width: 76px;
            height: 76px;
            object-fit: contain;
        }

        .pokedex-card h3 {
            margin: 6px 0;
            color: #f1f5f9;
        }

        .pokedex-card .pokemon-id {
            display: block;
            margin-bottom: 10px;
        }

        .pokedex-card .caught-option {
            display: flex;
            justify-content: center;
            align-items: center;
            gap: 7px;
            color: #cbd5e1;
            font-size: 13px;
            cursor: pointer;
        }

        .pokemon-card[hidden] {
            display: none;
        }

        @media (max-width: 600px) {
            .pokemon-summary {
                gap: 10px;
                padding: 10px;
            }

            .pokemon-catch-rate {
                display: none;
            }

            .pokemon-sprite-container {
                width: 54px;
            }

            .pokemon-sprite-container .pokemon-sprite {
                width: 48px;
                height: 48px;
            }

            .pokemon-name {
                font-size: 14px;
            }
        }
    `;

    document.head.appendChild(style);
}

// --------------------------------------------------
// NAVIGATION
// --------------------------------------------------

function switchView(view) {
    const showLiveRoute = view === "live-route";

    liveRouteTab.classList.toggle("active", showLiveRoute);
    pokedexTab.classList.toggle("active", !showLiveRoute);

    liveRouteView.classList.toggle("active", showLiveRoute);
    pokedexView.classList.toggle("active", !showLiveRoute);

    if (!showLiveRoute && !pokedexLoaded) {
        loadPokedex();
    }
}

liveRouteTab.addEventListener("click", () => {
    switchView("live-route");
});

pokedexTab.addEventListener("click", () => {
    switchView("pokedex");
});

// --------------------------------------------------
// LIVE ROUTE
// --------------------------------------------------

async function loadCurrentRoute() {
    if (routeRequestRunning) return;

    routeRequestRunning = true;

    try {
        const response = await fetch("/api/current-route");

        if (!response.ok) {
            throw new Error(`API returned status ${response.status}`);
        }

        const data = await response.json();

        currentRouteData = data;

        if (data.route !== currentDisplayedRoute) {
            updateDashboard(data);
            currentDisplayedRoute = data.route;
        } else {
            updateLiveCaughtStatus(data);
        }

        statusElement.textContent = "Connected";
        statusElement.style.color = "#4ade80";

    } catch (error) {
        console.error("Failed to load route:", error);

        statusElement.textContent = "Connection failed";
        statusElement.style.color = "#f87171";

    } finally {
        routeRequestRunning = false;
    }
}

function updateDashboard(data) {
    routeElement.textContent = data.route || "No route detected";

    const pokemon = data.pokemon || [];

    pokemonCount.textContent = `${pokemon.length} Pokémon`;
    pokemonList.replaceChildren();

    if (pokemon.length === 0) {
        pokemonList.textContent = "No Pokémon found on this route.";
        return;
    }

    pokemon.forEach(entry => {
        pokemonList.appendChild(createPokemonCard(entry));
    });

    applyLiveFilter();
}

// --------------------------------------------------
// LIVE ROUTE POKÉMON CARDS
// --------------------------------------------------

function createPokemonCard(pokemon) {
    const card = document.createElement("details");
    card.className = "pokemon-card";
    card.dataset.pokemonId = pokemon.id;
    card.dataset.caught = String(Boolean(pokemon.caught));

    const summary = document.createElement("summary");
    summary.className = "pokemon-summary";

    // Sprite and ID.
    const spriteContainer = document.createElement("div");
    spriteContainer.className = "pokemon-sprite-container";

    const sprite = document.createElement("img");
    sprite.className = "pokemon-sprite";
    sprite.src = `/sprites/${pokemon.sprite}`;
    sprite.alt = pokemon.name;

    const spriteId = document.createElement("span");
    spriteId.className = "pokemon-id";
    spriteId.textContent = `#${pokemon.id}`;

    spriteContainer.append(sprite, spriteId);

    // Pokémon name and ID.
    const nameContainer = document.createElement("div");
    nameContainer.className = "pokemon-name-container";

    const name = document.createElement("span");
    name.className = "pokemon-name";
    name.textContent = pokemon.name;

    const nameId = document.createElement("span");
    nameId.className = "pokemon-id";
    nameId.textContent = `Pokédex #${pokemon.id}`;

    nameContainer.append(name, nameId);

    // Catch rate.
    const catchRate = document.createElement("span");
    catchRate.className = "pokemon-catch-rate";
    catchRate.textContent = `Catch rate: ${pokemon.catch_rate}`;

    // Caught circle.
    const caughtButton = document.createElement("button");
    caughtButton.type = "button";
    caughtButton.className = "caught-indicator";
    caughtButton.setAttribute("role", "checkbox");
    caughtButton.setAttribute("aria-label", `Mark ${pokemon.name} as caught`);
    caughtButton.setAttribute("aria-checked", String(Boolean(pokemon.caught)));

    // IMPORTANT:
    // Prevent the circle click from opening the details dropdown.
    caughtButton.addEventListener("click", event => {
        event.preventDefault();
        event.stopPropagation();

        const newStatus = caughtButton.getAttribute("aria-checked") !== "true";

        setPokemonCaught(pokemon.id, newStatus);
    });

    // Expand arrow.
    const expandIcon = document.createElement("span");
    expandIcon.className = "pokemon-expand-icon";
    expandIcon.textContent = "⌄";
    expandIcon.setAttribute("aria-hidden", "true");

    summary.append(
        spriteContainer,
        nameContainer,
        catchRate,
        caughtButton,
        expandIcon
    );

    // Encounter information.
    const encounterContainer = document.createElement("div");
    encounterContainer.className = "encounter-container";

    const encounters = pokemon.encounters || [];

    if (encounters.length === 0) {
        const empty = document.createElement("p");
        empty.textContent = "No encounter information available.";
        encounterContainer.appendChild(empty);
    } else {
        encounters.forEach(encounter => {
            encounterContainer.appendChild(
                createEncounterDetails(encounter)
            );
        });
    }

    card.append(summary, encounterContainer);

    return card;
}

// --------------------------------------------------
// CAUGHT STATUS
// --------------------------------------------------

async function setPokemonCaught(id, caught) {
    const previousStatus = getCaughtStatus(id);

    // Update the screen immediately.
    updateLocalCaughtStatus(id, caught);

    // Remember this update so a polling response cannot undo it.
    const updateToken = Symbol();
    pendingCaughtUpdates.set(id, updateToken);

    try {
        const response = await fetch(`/api/caught/${id}`, {
            method: caught ? "POST" : "DELETE"
        });

        if (!response.ok) {
            throw new Error(`API returned status ${response.status}`);
        }

        console.log(`${id} caught status saved: ${caught}`);

    } catch (error) {
        console.error("Failed to save caught status:", error);

        if (pendingCaughtUpdates.get(id) === updateToken) {
            updateLocalCaughtStatus(id, previousStatus);

            statusElement.textContent = "Failed to save caught status";
            statusElement.style.color = "#f87171";
        }

    } finally {
        if (pendingCaughtUpdates.get(id) === updateToken) {
            pendingCaughtUpdates.delete(id);
        }
    }
}

function getCaughtStatus(id) {
    const pokemon = allPokemon.find(entry => entry.id === id);

    if (pokemon) return Boolean(pokemon.caught);

    const routePokemon = currentRouteData?.pokemon?.find(
        entry => entry.id === id
    );

    return Boolean(routePokemon?.caught);
}

function updateLocalCaughtStatus(id, caught) {
    // Update Pokédex data.
    allPokemon.forEach(pokemon => {
        if (pokemon.id === id) {
            pokemon.caught = caught;
        }
    });

    // Update current route data.
    if (currentRouteData?.pokemon) {
        currentRouteData.pokemon.forEach(pokemon => {
            if (pokemon.id === id) {
                pokemon.caught = caught;
            }
        });
    }

    // Update the Live Route card.
    const card = pokemonList.querySelector(
        `.pokemon-card[data-pokemon-id="${id}"]`
    );

    if (card) {
        updatePokemonCard(card, caught);
    }

    updatePokedexProgress();
    renderPokedex();
    applyLiveFilter();
}

function updatePokemonCard(card, caught) {
    card.dataset.caught = String(caught);

    const button = card.querySelector(".caught-indicator");

    if (button) {
        button.setAttribute("aria-checked", String(caught));
        button.setAttribute(
            "aria-label",
            caught
                ? `Mark ${card.querySelector(".pokemon-name").textContent} as uncaught`
                : `Mark ${card.querySelector(".pokemon-name").textContent} as caught`
        );
    }
}

// Synchronize data received from the server.
function updateLiveCaughtStatus(data) {
    const pokemon = data.pokemon || [];

    pokemon.forEach(entry => {
        // Don't overwrite a change currently being saved.
        if (pendingCaughtUpdates.has(entry.id)) return;

        const caught = Boolean(entry.caught);

        const card = pokemonList.querySelector(
            `.pokemon-card[data-pokemon-id="${entry.id}"]`
        );

        if (card) {
            updatePokemonCard(card, caught);
        }

        allPokemon.forEach(pokedexPokemon => {
            if (pokedexPokemon.id === entry.id) {
                pokedexPokemon.caught = caught;
            }
        });
    });

    updatePokedexProgress();
    renderPokedex();
    applyLiveFilter();
}

// --------------------------------------------------
// LIVE ROUTE FILTER
// --------------------------------------------------

function applyLiveFilter() {
    const showUncaughtOnly = uncaughtFilter.checked;

    pokemonList.querySelectorAll(".pokemon-card").forEach(card => {
        const caught = card.dataset.caught === "true";

        card.hidden = showUncaughtOnly && caught;
    });
}

uncaughtFilter.addEventListener("change", applyLiveFilter);

// --------------------------------------------------
// POKEDEX
// --------------------------------------------------

async function loadPokedex() {
    try {
        const response = await fetch("/api/pokemon");

        if (!response.ok) {
            throw new Error(`API returned status ${response.status}`);
        }

        allPokemon = await response.json();
        pokedexLoaded = true;

        updatePokedexProgress();
        renderPokedex();

    } catch (error) {
        console.error("Failed to load Pokédex:", error);
        pokedexList.textContent = "Failed to load Pokédex.";
    }
}

// --------------------------------------------------
// POKEDEX PROGRESS
// --------------------------------------------------

function updatePokedexProgress() {
    const caught = allPokemon.filter(pokemon => pokemon.caught).length;
    const total = allPokemon.length;

    const percentage = total === 0 ? 0 : (caught / total) * 100;
    const rounded = Math.round(percentage);

    caughtCount.textContent = caught;
    totalCount.textContent = total;

    progressFill.style.width = `${percentage}%`;
    progressPercentage.textContent = `${rounded}%`;
    progressText.textContent = `${rounded}%`;

    if (progressCircle) {
        const degrees = percentage * 3.6;

        progressCircle.style.background =
            `conic-gradient(var(--green) ${degrees}deg, #303a4e ${degrees}deg)`;
    }
}

// --------------------------------------------------
// POKEDEX GRID
// --------------------------------------------------

function renderPokedex() {
    if (!pokedexList) return;

    const search = pokedexSearch.value.toLowerCase().trim();
    const filter = pokedexFilter.value;

    pokedexList.replaceChildren();

    const filteredPokemon = allPokemon.filter(pokemon => {
        const matchesSearch =
            pokemon.name.toLowerCase().includes(search) ||
            String(pokemon.id).includes(search);

        const matchesFilter =
            filter === "all" ||
            (filter === "caught" && pokemon.caught) ||
            (filter === "uncaught" && !pokemon.caught);

        return matchesSearch && matchesFilter;
    });

    if (filteredPokemon.length === 0) {
        pokedexList.textContent = "No Pokémon found.";
        return;
    }

    filteredPokemon.forEach(pokemon => {
        const card = document.createElement("div");
        card.className = "pokedex-card";
        card.dataset.pokemonId = pokemon.id;
        card.dataset.caught = String(Boolean(pokemon.caught));

        const sprite = document.createElement("img");
        sprite.className = "pokemon-sprite";
        sprite.src = `/sprites/${pokemon.sprite}`;
        sprite.alt = pokemon.name;

        const name = document.createElement("h3");
        name.textContent = pokemon.name;

        const id = document.createElement("span");
        id.className = "pokemon-id";
        id.textContent = `#${pokemon.id}`;

        const label = document.createElement("label");
        label.className = "caught-option";

        const checkbox = document.createElement("input");
        checkbox.type = "checkbox";
        checkbox.checked = Boolean(pokemon.caught);

        checkbox.addEventListener("change", () => {
            setPokemonCaught(pokemon.id, checkbox.checked);
        });

        label.append(checkbox, document.createTextNode(" Caught"));

        card.append(sprite, name, id, label);
        pokedexList.appendChild(card);
    });
}

pokedexSearch.addEventListener("input", renderPokedex);
pokedexFilter.addEventListener("change", renderPokedex);

// --------------------------------------------------
// ENCOUNTER DETAILS
// --------------------------------------------------

function createEncounterDetails(encounter) {
    const section = document.createElement("div");
    section.className = "encounter-details";

    const heading = document.createElement("h4");
    heading.textContent =
        `${encounter.type} — ${encounter.location_name}`;

    const details = [
        ["Level", formatLevel(encounter)],
        ["Season", encounter.season],
        ["Morning rarity", encounter.rarity_morning],
        ["Day rarity", encounter.rarity_day],
        ["Night rarity", encounter.rarity_night],
        ["3× Horde", encounter.is_horde_3x ? "Yes" : "No"],
        ["5× Horde", encounter.is_horde_5x ? "Yes" : "No"]
    ];

    section.appendChild(heading);

    details.forEach(([label, value]) => {
        const row = document.createElement("p");
        row.className = "encounter-row";

        const labelElement = document.createElement("strong");
        labelElement.textContent = label;

        const valueElement = document.createElement("span");
        valueElement.textContent =
            value === undefined || value === null || value === ""
                ? "Unknown"
                : String(value);

        row.append(labelElement, valueElement);
        section.appendChild(row);
    });

    return section;
}

function formatLevel(encounter) {
    if (encounter.min_level === encounter.max_level) {
        return String(encounter.min_level);
    }

    return `${encounter.min_level}-${encounter.max_level}`;
}

// --------------------------------------------------
// START APPLICATION
// --------------------------------------------------

injectAppStyles();
loadCurrentRoute();
setInterval(loadCurrentRoute, 3000);
