export type Signal = {
    label: string;
    transducer: string;
    unit: string;
    sample_rate: number;
};

export type Study = {
    id: number;
    subject_code: string;
    patient_id: number | null;
    study_type: string;
    overnight_study_id: number | null;
    research_consent: boolean;
    duration_seconds: number;
    deidentified_at: string | null;
    deidentified_sha256: string | null;
    signals: Signal[];
    created_at: string;
    analysis_status: 'queued' | 'running' | 'done' | 'failed' | null;
    analysis_error: string | null;
    analyzed_at: string | null;
    biomarkers: Biomarkers | null;
    height_cm: number | null;
    weight_kg: number | null;
    neck_cm: number | null;
};

export type Biomarkers = { collected_on: string | null } & Record<BiomarkerKey, number | null>;

export type BiomarkerKey =
    | 'il6'
    | 'il8'
    | 'tnf_alpha'
    | 'fasting_glucose'
    | 'total_cholesterol'
    | 'triglycerides'
    | 'hdl'
    | 'ldl'
    | 'vldl';

export type Questionnaire = {
    id: number;
    instrument: 'stop_bang' | 'ess' | 'fss';
    language: 'en' | 'hi';
    administered_on: string;
    items: number[];
    total: number;
};

export type MsltNap = {
    nap: number;
    lights_out: string | null;
    lights_on: string | null;
    sleep_latency_min: number | null;
    rem_latency_min: number | null;
    tst_min: number | null;
    n1_min: number | null;
    n2_min: number | null;
    n3_min: number | null;
    rem_min: number | null;
};

export type MsltSummary = {
    naps: number;
    mean_sleep_latency: number | null;
    soremps: number;
    group: 'sleepy_osa' | 'non_sleepy_osa' | null;
};

export type AISummary = {
    status: 'queued' | 'running' | 'done' | 'failed';
    error: string | null;
    model: string;
    overview: string | null;
    key_measures: string[] | null;
    removed: number;
    outdated: boolean;
    updated_at: string;
    facts: {
        columns: { label: string; detail: string; flags: { text: string }[] }[];
        measures: { label: string; unit: string; values: string[]; medians: number[] }[];
        notes: string[];
    };
};

export type Account = {
    id: number;
    name: string;
    email: string;
    role: string;
    job_title: string | null;
    department: string | null;
    suspended_at: string | null;
    created_at: string;
};

export type Permission = { label: string; allowed: Record<string, boolean> };

export type AuditEntry = {
    id: number;
    user_id: number | null;
    action: string;
    ip: string | null;
    created_at: string;
    user?: { name: string; role: string } | null;
    study?: { subject_code: string } | null;
    target_user?: { id: number; name: string } | null;
};

/** study.view.identified reads as "Study view identified". */
export function auditAction(action: string) {
    const words = action.replace(/[._]/g, ' ');
    return words.charAt(0).toUpperCase() + words.slice(1);
}

export type LinkedStudy = { id: number; subject_code: string; study_type: string; recorded_on: string };

export type StudyLinks = {
    overnightCandidates?: LinkedStudy[];
    overnightStudy?: LinkedStudy | null;
    napStudies?: LinkedStudy[];
};

export type Attachment = { id: number; kind: string; content_type: string; size: number; created_at: string };

export const STUDY_TYPES: Record<string, string> = {
    diagnostic: 'Diagnostic PSG',
    titration: 'PAP titration',
    split_night: 'Split night',
    hsat: 'Home sleep apnea test',
    mslt: 'MSLT',
    mwt: 'MWT',
};

export const PHENOTYPES: Record<string, string> = { sleepy_osa: 'Sleepy OSA', non_sleepy_osa: 'Non-sleepy OSA' };

/** One value that can be compared across patients or nights; the server owns the list. */
export type Metric = { name: string; label: string; unit: string; category: string };

export type MetricValues = Record<string, number | null>;

export function metricsByCategory(metrics: Metric[]) {
    return [...new Set(metrics.map((m) => m.category))].map((category) => ({
        category,
        metrics: metrics.filter((m) => m.category === category),
    }));
}

export function metricTitle(m: Metric) {
    return m.unit ? `${m.label} (${m.unit})` : m.label;
}

/** Rounds by the size of `like`, so a spread gets the same decimals as its mean. */
export function figure(v: number | null | undefined, like = v ?? 0) {
    if (v == null) return '—';
    const size = Math.abs(like);
    return v.toLocaleString('en', { maximumFractionDigits: size < 1 ? 3 : size < 100 ? 2 : 1 });
}

export function hours(seconds: number) {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    return `${h}h ${String(m).padStart(2, '0')}m`;
}

export type Stage = 'WAKE' | 'N1' | 'N2' | 'N3' | 'REM' | 'UNS';

export type ScoredEvent = {
    type:
        | 'obstructive_apnea'
        | 'central_apnea'
        | 'mixed_apnea'
        | 'apnea'
        | 'hypopnea'
        | 'desaturation'
        | 'arousal'
        | 'plm'
        | 'tachycardia'
        | 'bradycardia'
        | 'asystole';
    start: number;
    duration: number;
    stage?: Stage;
    nadir?: number;
    desat?: number | null;
    arousal?: boolean;
    rules?: string[];
    cause?: 'respiratory' | 'plm' | 'spontaneous';
    drop?: number | null;
    source?: 'manual' | 'imported';
    pending?: boolean;
};

type Maybe = number | null;

export type Analysis = {
    engine: string;
    manual: string;
    epoch_seconds: number;
    patient: { age: Maybe; population: 'adult' | 'pediatric' | 'unknown' };
    study: { type: string; supplemental_o2: boolean };
    lights: { out: number; on: number; source: 'recording' | 'clinician' };
    channels: Record<string, string | null>;
    hypnogram: Stage[];
    auto_hypnogram?: Stage[];
    confidence: number[];
    scoring?: {
        edited_epochs: number[];
        imported?: { format: string; epochs: number } | null;
        added_events: number;
        deleted_events: number;
    };
    /** Automatic against imported manual staging. */
    agreement?: {
        epochs: number;
        percent: number;
        kappa: Maybe;
        stages: Record<Exclude<Stage, 'UNS'>, { manual: number; auto: number; sensitivity: Maybe; precision: Maybe }>;
    } | null;
    /** Automatic against imported events, by group; indices per hour of sleep. */
    event_agreement?: Partial<
        Record<
            'respiratory' | 'desaturation' | 'arousal' | 'plm',
            {
                manual: number;
                auto: Maybe;
                found: Maybe;
                manual_index: Maybe;
                auto_index: Maybe;
                sensitivity: Maybe;
                precision: Maybe;
            }
        >
    >;
    signal_loss?: { channel: string; minutes: number; episodes: number } | null;
    aperiodic?: {
        channel: string;
        band_hz: number[];
        method: string;
        stages: Partial<Record<Stage, { exponent: Maybe; r2: Maybe }>>;
    } | null;
    ecg?: { beats: number; mean: Maybe; longest_pause_s: number; pauses?: number } & Partial<Record<Stage, number>>;
    stats: Record<string, Maybe>;
    rules: Record<string, string>;
    warnings: string[];
    microstructure: {
        spindles?: Microstructure;
        slow_waves?: Microstructure;
        rems?: { count: number; density: Maybe };
        excluded_nrem_minutes?: number;
        coupling?: {
            channel: string;
            sigma_hz: number[];
            phase_convention: string;
            stages: Partial<
                Record<'N2' | 'N3', { count: number; phase_deg: Maybe; vector_length: Maybe; ndpac: Maybe }>
            >;
        };
    } | null;
    bandpower: Partial<Record<Stage, Record<string, number>>> | null;
    spectral?: {
        channel: string;
        absolute_uv2: Partial<Record<Stage, { Delta: number; Sigma: number }>>;
        swa_dissipation: {
            channel: string;
            band_hz: number[];
            first: Maybe;
            last: Maybe;
            ratio: Maybe;
            drop_pct: Maybe;
            note?: string;
        };
    } | null;
    events: ScoredEvent[];
    arousals: {
        count: number;
        index: Maybe;
        respiratory: number;
        plm: number;
        spontaneous: number;
        rule: string;
    };
    spo2?: {
        mean: Maybe;
        min: Maybe;
        threshold: number;
        t90_minutes: number;
        t90_percent: Maybe;
        desaturations_3: number;
        desaturations_4: number;
        odi3: Maybe;
        odi4: Maybe;
        smoothing_s: number;
        min_desaturation_s: number;
    };
    pulse?: {
        source: string;
        mean?: number;
        min?: number;
        max?: number;
        recording_min?: number;
        recording_max?: number;
        tachycardia?: { episodes: number; extreme: Maybe };
        bradycardia?: { episodes: number; extreme: Maybe };
    } & Partial<Record<Stage, number>>;
    respiratory?: {
        pressure_channel: string | null;
        thermal_channel: string | null;
        effort_channel: string | null;
        obstructive_apneas: number;
        central_apneas: number;
        mixed_apneas: number;
        unclassified_apneas: number;
        hypopneas: number;
        hypopneas_4: number;
        ai: Maybe;
        hi: Maybe;
        cai: Maybe;
        ahi: Maybe;
        ahi_4: Maybe;
        ahi_rem: Maybe;
        ahi_nrem: Maybe;
        events_in_wake: number;
        severity: 'normal' | 'mild' | 'moderate' | 'severe' | null;
        severity_source: string;
        hypopnea_rule: string;
        cheyne_stokes: { present: boolean; events: number; rule: string };
        hypoxic_burden?: { value: Maybe; unit: string; events: number; method: string } | null;
    };
    plm?: {
        channels: string[];
        resting_uv: Record<string, number>;
        leg_movements: number;
        excluded_respiratory: number;
        plm: number;
        plmi: Maybe;
        plm_arousals: number;
        plmsari: Maybe;
    };
};

export type AnalysisSummary = { tst: number | null; se: number | null; ahi: number | null; odi3: number | null };

export function minutes(m: number | null | undefined) {
    return m == null ? '—' : hours(m * 60);
}

export type StageEvents = { count: number; minutes: number; density: Maybe } & Record<string, Maybe>;

export type Microstructure = {
    channel?: string;
    count: number;
    density: Maybe;
    detector?: string;
    stages?: Partial<Record<'N2' | 'N3', StageEvents>>;
    subtypes?: Record<'slow' | 'fast', Partial<Record<'N2' | 'N3', StageEvents>>>;
};
