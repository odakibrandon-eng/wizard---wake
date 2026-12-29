const stages = [
  {
    name: "The Ashenwood",
    subtitle: "Something stirs in the pines",
    scene: "The trees have gone silver with ash",
    description: "A trail of pale footprints cuts through the pines. Somewhere in the dark, branches snap against the wind.",
    enemy: "Moss Stalker",
    enemyTitle: "A shape between the trees",
    enemyDescription: "Its bark-split hide is threaded with blue fire. It lunges the moment you step off the road.",
    hp: 25,
    damage: 5,
    reward: "You find a warm ember-stone among the roots.",
    seal: "✧"
  },
  {
    name: "Hollow Crypt",
    subtitle: "Below the old chapel",
    scene: "The bells ring beneath the earth",
    description: "The chapel door hangs open. Down below, old names have been scratched from every stone.",
    enemy: "Crypt Warden",
    enemyTitle: "A promise kept too long",
    enemyDescription: "The warden rises in a clatter of iron, still bound to an oath the living have forgotten.",
    hp: 34,
    damage: 7,
    reward: "A silvered charm rests on the warden's empty throne.",
    seal: "☽"
  },
  {
    name: "Starwatch",
    subtitle: "A tower above the clouds",
    scene: "The sky is full of falling stars",
    description: "The observatory tilts over a sea of clouds. Someone has redrawn the constellations in blood-red ink.",
    enemy: "Astral Sentinel",
    enemyTitle: "The stars have teeth",
    enemyDescription: "A faceless guardian unthreads itself from the night sky and blocks the final stair.",
    hp: 42,
    damage: 8,
    reward: "The observatory's star-map points to Blackspire Keep.",
    seal: "✦"
  },
  {
    name: "Blackspire Keep",
    subtitle: "The wizard's last refuge",
    scene: "At the end of the ashfall",
    description: "The dark tower drinks the dawn. A single window burns above its iron gate.",
    enemy: "Malovar, the Ashen",
    enemyTitle: "At last, the wizard",
    enemyDescription: "He looks almost ordinary. Only the shadows at his feet move when he stands still.",
    hp: 68,
    damage: 10,
    reward: "The ashfall stops. Somewhere, a bell rings once.",
    seal: "☼"
  }
];

const state = {
  stage: 0,
  playerHp: 100,
  mana: 30,
  potions: 3,
  level: 1,
  xp: 0,
  gold: 0,
  relics: 0,
  enemyHp: 0,
  inBattle: false,
  finished: false,
  lastReward: null
};

const byId = (id) => document.getElementById(id);
const playerHealthLabel = byId("player-health-label");
const playerHealthFill = byId("player-health-fill");
const playerManaLabel = byId("player-mana-label");
const playerManaFill = byId("player-mana-fill");
const potionCount = byId("potion-count");
const enemyStatus = byId("enemy-status");
const enemyHealthLabel = byId("enemy-health-label");
const enemyHealthFill = byId("enemy-health-fill");
const xpLabel = byId("xp-label");
const xpFill = byId("xp-fill");
const actionArea = byId("action-area");
const logList = byId("log-list");
const routeList = byId("route-list");

function currentStage() {
  return stages[state.stage];
}

function updateVitals() {
  playerHealthLabel.textContent = `${state.playerHp} / 100`;
  playerHealthFill.style.width = `${state.playerHp}%`;
  playerManaLabel.textContent = `${state.mana} / 30`;
  playerManaFill.style.width = `${(state.mana / 30) * 100}%`;
  potionCount.textContent = state.potions;
  byId("level-badge").textContent = `LV ${state.level}`;
  byId("avatar-level").textContent = `LV. ${state.level}`;
  byId("gold-count").textContent = state.gold;
  byId("relic-count").textContent = state.relics;
  xpLabel.textContent = `${state.xp} / 100 XP`;
  xpFill.style.width = `${state.xp}%`;
  if (state.inBattle) {
    enemyHealthLabel.textContent = `${state.enemyHp} / ${currentStage().hp}`;
    enemyHealthFill.style.width = `${(state.enemyHp / currentStage().hp) * 100}%`;
  }
}

function addLog(message) {
  const item = document.createElement("li");
  const bullet = document.createElement("span");
  const text = document.createElement("span");
  const time = document.createElement("time");
  bullet.className = "log-bullet";
  text.textContent = message;
  time.textContent = "JUST NOW";
  item.append(bullet, text, time);
  logList.prepend(item);
  while (logList.children.length > 5) logList.lastElementChild.remove();
}

function updateRoute() {
  const stops = [...routeList.children];
  stops.forEach((stop, index) => {
    stop.classList.toggle("complete", index < state.stage || state.finished);
    stop.classList.toggle("current", index === state.stage && !state.finished);
    stop.classList.toggle("locked", index > state.stage && !state.finished);
    stop.querySelector(".route-state").textContent =
      index < state.stage || state.finished ? "DONE" : index === state.stage && !state.finished ? (state.inBattle ? "NOW" : "HERE") : "—";
  });
  byId("route-progress").textContent = `${state.finished ? 4 : state.stage} / 4`;
}

function showIntro() {
  if (state.finished) {
    byId("scene-kicker").textContent = "THE VALLEY REMEMBERS";
    byId("scene-title").textContent = "A quiet worth fighting for";
    byId("scene-description").textContent = "The ash lifts from the hills. Far below, the first morning bell rings.";
    byId("scene-counter").textContent = "THE END";
    byId("encounter-kicker").textContent = "THE WIZARD IS DEFEATED";
    byId("encounter-title").textContent = "You brought back the dawn.";
    byId("encounter-copy").textContent = "The road is yours again. The valley will tell this story long after the last ember fades.";
    enemyStatus.hidden = true;
    actionArea.replaceChildren(createButton("Play again", "primary-button", resetGame));
    return;
  }

  const stage = currentStage();
  byId("scene-art").dataset.stage = String(state.stage + 1);
  byId("scene-art").classList.remove("battle");
  byId("scene-kicker").textContent = state.stage === 0 ? "THE NORTHERN MARCH" : `CHAPTER ${String(state.stage + 1).padStart(2, "0")}`;
  byId("scene-title").textContent = stage.scene;
  byId("scene-description").textContent = stage.description;
  byId("scene-counter").textContent = `CHAPTER ${String(state.stage + 1).padStart(2, "0")}  /  04`;
  byId("encounter-kicker").textContent = state.lastReward || "THE TRAIL AHEAD";
  byId("encounter-title").textContent = stage.name;
  byId("encounter-copy").textContent = stage.description;
  byId("enemy-seal").textContent = stage.seal;
  enemyStatus.hidden = true;
  actionArea.replaceChildren();

  const start = createButton(state.stage === 0 ? "Begin the hunt" : "Continue the journey", "primary-button", startEncounter);
  start.insertAdjacentHTML("beforeend", "<span aria-hidden=\"true\">→</span>");
  actionArea.append(start);
  updateRoute();
}

function createButton(label, className, onClick) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.textContent = label;
  button.addEventListener("click", onClick);
  return button;
}

function startEncounter() {
  const stage = currentStage();
  state.lastReward = null;
  state.enemyHp = stage.hp;
  state.inBattle = true;
  byId("scene-art").classList.add("battle");
  byId("scene-kicker").textContent = `THREAT: ${stage.enemy.toUpperCase()}`;
  byId("scene-title").textContent = stage.enemyTitle;
  byId("scene-description").textContent = stage.enemyDescription;
  byId("encounter-kicker").textContent = "IT STANDS IN YOUR WAY";
  byId("encounter-title").textContent = stage.enemy;
  byId("encounter-copy").textContent = stage.enemyDescription;
  byId("enemy-seal").textContent = stage.seal;
  byId("enemy-name").textContent = stage.enemy;
  enemyStatus.hidden = false;
  addLog(`You encounter ${stage.enemy}.`);
  showCombatActions();
  updateVitals();
  updateRoute();
}

function showCombatActions() {
  actionArea.replaceChildren();
  const attack = createButton("Strike", "action-button attack", () => playerAction("attack"));
  const cast = createButton("Cast · 10 focus", "action-button cast", () => playerAction("cast"));
  const heal = createButton("Use draught", "action-button heal", () => playerAction("heal"));
  cast.disabled = state.mana < 10;
  heal.disabled = state.potions < 1 || state.playerHp >= 100;
  actionArea.append(attack, cast, heal);
}

function playerAction(action) {
  if (!state.inBattle || state.finished) return;
  let damage = 0;
  if (action === "attack") {
    const bonus = (state.level - 1) * 2;
    damage = randomInt(10 + bonus, 15 + bonus);
    addLog(`You strike ${currentStage().enemy} for ${damage} damage.`);
  } else if (action === "cast") {
    if (state.mana < 10) return;
    state.mana -= 10;
    damage = randomInt(19 + (state.level - 1) * 3, 25 + (state.level - 1) * 3);
    addLog(`Your spell hits for ${damage} damage.`);
  } else {
    if (state.potions < 1 || state.playerHp >= 100) return;
    const restored = Math.min(32, 100 - state.playerHp);
    state.playerHp += restored;
    state.potions -= 1;
    addLog(`You drink a healing draught and recover ${restored} vitality.`);
  }

  state.enemyHp = Math.max(0, state.enemyHp - damage);
  updateVitals();
  if (state.enemyHp <= 0) {
    winEncounter();
    return;
  }

  const incoming = randomInt(Math.max(2, currentStage().damage - 2), currentStage().damage + 1);
  state.playerHp = Math.max(0, state.playerHp - incoming);
  addLog(`${currentStage().enemy} hits you for ${incoming} damage.`);
  updateVitals();
  if (state.playerHp <= 0) {
    loseEncounter();
    return;
  }
  showCombatActions();
}

function winEncounter() {
  const stage = currentStage();
  state.inBattle = false;
  const xpReward = 60;
  const goldReward = 25;
  state.xp += xpReward;
  state.gold += goldReward;
  state.relics += 1;
  let leveledUp = false;
  while (state.xp >= 100) {
    state.xp -= 100;
    state.level += 1;
    leveledUp = true;
  }
  state.lastReward = `QUEST COMPLETE · +${xpReward} XP · +${goldReward} GOLD`;
  addLog(`Victory! +${xpReward} XP, +${goldReward} gold, and a relic.`);
  if (leveledUp) addLog(`Level up! Rowan reached level ${state.level}.`);
  addLog(stage.reward);
  state.stage += 1;
  if (state.stage >= stages.length) {
    state.finished = true;
    addLog("Malovar is defeated. The ashfall ends.");
  } else {
    state.playerHp = Math.min(100, state.playerHp + 12);
    state.mana = Math.min(30, state.mana + 10);
    addLog("You catch your breath: +12 vitality, +10 focus.");
  }
  updateVitals();
  updateRoute();
  showIntro();
}

function loseEncounter() {
  state.inBattle = false;
  addLog("You fall beneath the ash. The valley waits for another hero.");
  actionArea.replaceChildren();
  byId("encounter-kicker").textContent = "THE TRAIL GOES COLD";
  byId("encounter-title").textContent = "The hunt is not over.";
  byId("encounter-copy").textContent = "Take a breath, gather your courage, and try the road again.";
  const retry = createButton("Rise and try again", "primary-button", resetGame);
  retry.insertAdjacentHTML("beforeend", "<span aria-hidden=\"true\">→</span>");
  actionArea.append(retry);
  updateRoute();
}

function randomInt(min, max) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

function resetGame() {
  state.stage = 0;
  state.playerHp = 100;
  state.mana = 30;
  state.potions = 3;
  state.level = 1;
  state.xp = 0;
  state.gold = 0;
  state.relics = 0;
  state.enemyHp = 0;
  state.inBattle = false;
  state.finished = false;
  state.lastReward = null;
  logList.replaceChildren();
  addLog("The trail begins at the edge of the Northern March.");
  updateVitals();
  updateRoute();
  showIntro();
}

byId("start-button").addEventListener("click", startEncounter);
byId("reset-button").addEventListener("click", resetGame);
updateVitals();
