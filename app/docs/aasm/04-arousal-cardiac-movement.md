# Ch V–VII: Arousals, cardiac events, movements

## Ch V: Arousals (PDF p.49)

**V.A.1 (R)**: score an arousal during N1, N2, N3 or R when there is an **abrupt shift in EEG frequency** (alpha, theta
or >16 Hz, but not spindles) lasting **≥3 s**, preceded by **≥10 s of stable sleep**. During R it also needs a chin EMG
increase lasting **≥1 s** at the same time.

**V.A.2 (R)**: an arousal that runs straight into W is scored, and so is the W.

- Judge arousals on frontal, central and occipital leads (N1). Respiratory or other channels can help, but an arousal
  cannot be scored from them alone (N2).
- Arousals that meet all criteria inside a **W epoch** between lights out and lights on still count toward the
  arousal index (N3). The 10 s of preceding sleep can fall in an epoch scored W, because that epoch holds less than
  15 s of sleep (Fig 1).
- Labeling arousals as respiratory, limb-movement or spontaneous is useful (N4). In the CRM, store
  `cause ∈ {respiratory, plm, spontaneous}` on each arousal event.

## Ch VI: Cardiac (PDF p.50–52)

### Technical

- **R**: a single modified ECG lead II on the torso: negative electrode below the right clavicle at the
  mid-clavicular line, positive electrode on the left lower chest at the anterior axillary line, 6th–7th intercostal
  space.
- **O**: a modified lead I (below each clavicle). Switch to lead II if lead I is not artifact-free.
- Standard ECG electrodes beat EEG electrodes for artifact. A 10–15 s page helps in reading arrhythmias. A single lead
  cannot assess ST or T waves.

### Event rules (all R)

| Event | Criterion | Age |
|---|---|---|
| Sinus tachycardia during sleep | Sinus HR **>90 bpm** sustained for **>30 s** | Adults |
| Sinus bradycardia during sleep | Sinus HR **<40 bpm** sustained for **>30 s** | 6 years to adult |
| Asystole | Pause **>3 s** during sleep | 6 years to adult |
| Wide complex tachycardia | ≥3 consecutive beats at **>100/min**, QRS **≥120 ms** | All |
| Narrow complex tachycardia | ≥3 consecutive beats at **>100/min**, QRS **<120 ms** | All |
| Atrial fibrillation | Irregularly irregular QRS, no consistent P waves, varying rapid oscillations | All |
| 2nd degree AV block, Mobitz I | PR lengthens until a P wave is not conducted | All |
| 2nd degree AV block, Mobitz II | PR fixed for the two beats before a non-conducted P wave | All |
| 3rd degree AV block | P waves and QRS complexes fully independent | All |
| Pacemaker rhythm | Pacing spikes before P (atrial), before QRS (ventricular), or both | All |

- Report only when signal quality allows; otherwise describe the abnormality in general terms (N1).
- Report ectopy: sustained bigeminy or trigeminy, frequent PACs or PVCs (N2).
- The >30 s requirement separates true sustained rhythms from brief rate changes caused by respiratory events or
  arousals (N5).
- Normal heart rate in children depends on age. No pediatric tachycardia threshold is given (N4).
- Raise the high-frequency filter on the display to see pacing spikes (N6).

## Ch VII: Movements (PDF p.53–59)

### A. Technical

| Muscle | Electrode placement | Status |
|---|---|---|
| Anterior tibialis (both legs) | Lengthwise, 2–3 cm apart or 1/3 of the muscle length, whichever is shorter. A separate channel per leg is strongly preferred | R |
| Leg EMG | No 60 Hz notch. Impedance <10 kΩ, <5 kΩ preferred | R |
| Arms: flexor digitorum superficialis or extensor digitorum communis, both arms | 2–3 cm apart | R for an RBD workup, O for standard studies |
| Masseter (bruxism) | Extra to chin EMG, 2–3 cm apart, or a single electrode referenced to a chin electrode | O |
| Large muscles, e.g. neck paraspinals (RMD) | Bipolar | O |

- RBD diagnosis (**R**) needs time-synced video PSG with audio showing complex behaviors or vocalizations in REM, or a
  typical history of dream enactment, **plus** PSG evidence of RWA.
- RMD diagnosis (**R**) needs time-synced video PSG.

### B. PLMS (R)

**Candidate leg movement (LM)**:

- duration **0.5–10 s**;
- onset where EMG rises **8 µV above resting EMG**;
- end at the start of a period of **≥0.5 s** where EMG stays **≤2 µV above resting**;
- the LM must at least partly overlap an epoch scored as sleep.

Resting EMG must be stable at no more than ±10 µV, or ±5 µV when rectified (N1).

**PLMS series**:

- ≥4 consecutive LMs;
- period length (onset to onset) of **5–90 s**;
- LMs in the two legs with onsets **<5 s** apart count as **one** LM, timed from the first onset.

Further rules:

- An arousal and a PLM are **associated** if they overlap, or if <0.5 s separates the end of one from the start of the
  other, in either order.
- **Do not score** an LM that falls between 0.5 s before and 0.5 s after an apnea, hypopnea or RERA.
- Wake lasting <90 s does not break a series; LMs on both sides of it can belong to the same series. An LM inside a
  wake epoch is not a PLMS.
- PLMs <10 s apart that each come with an EEG change: only the first EEG change counts as an arousal, so only one PLMS
  is arousal-associated (N2).

### C. Bruxism (R)

- Chin or masseter EMG rising to **≥2× background**.
- Phasic: bursts of **0.25–2 s**, at least 3 in a regular sequence. Tonic: a burst **>2 s**.
- A new episode needs **≥3 s** of stable background first.
- With audio and video, ≥2 audible grinding episodes per night without epileptic discharges is reliable.

### D. REM sleep without atonia (scoring is O; definitions are R)

All amplitudes are relative to the **R atonia level**, or the lowest NREM amplitude if there is no atonia.

| Term | Definition |
|---|---|
| Tonic (sustained) activity | ≥50% of an R epoch with chin EMG ≥2× atonia. It may be built from several segments, each >5 s |
| Phasic (transient) activity | Split the R epoch into 10 mini-epochs of 3 s; ≥5 of them hold bursts of 0.1–5.0 s at ≥2× atonia in chin or limb EMG |
| Any chin activity | ≥2× atonia, of any duration |

An epoch **has RWA** if it shows tonic chin activity, **or** phasic chin or limb activity, **or** ≥50% of its 3 s
mini-epochs hold any chin activity or limb bursts of 0.1–5 s at ≥2× atonia (SINBAR criteria).

**RWA index** = R epochs with RWA / all R epochs × 100.

LMs that belong to a PLMS series do not count toward RWA. An epoch with tonic RWA can still be scored R if it meets
the other R criteria or is next to R. The report must name the leads used.

Reference: Frauscher B et al., *Sleep* 2012;35(6):835-847.

### E. Rhythmic movement disorder (R)

Frequency **0.5–2.0 Hz**, ≥4 movements per cluster, each burst ≥2× background EMG.

### F. Other movements (O; incidental and benign)

| Pattern | Criteria |
|---|---|
| ALMA (alternating leg muscle activation) | ≥4 alternating bursts between left and right legs, 0.5–3.0 Hz, at sleep onset or during an arousal. Bursts usually last 100–500 ms |
| HFT (hypnagogic foot tremor) | ≥4 bursts in a train, 0.3–4.0 Hz. Bursts usually last 250–1000 ms |
| EFM (excessive fragmentary myoclonus) | Bursts usually ≤150 ms, ≥5 potentials per minute, over ≥20 min of NREM |
