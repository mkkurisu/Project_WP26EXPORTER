import { useEffect, useRef, useState } from "react";
import { Pause, Play } from "lucide-react";
import { useI18n } from "../../i18n";
import { formatDuration } from "./format";

const SPEEDS = [1, 1.5, 2] as const;

export function AudioPlayer({ src }: { src: string }) {
  const { t } = useI18n();
  const audioRef = useRef<HTMLAudioElement | null>(null);
  const [playing, setPlaying] = useState(false);
  const [time, setTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [speedIdx, setSpeedIdx] = useState(0);

  useEffect(() => {
    const el = audioRef.current;
    if (!el) return;
    el.playbackRate = SPEEDS[speedIdx] ?? 1;
  }, [speedIdx]);

  useEffect(() => {
    return () => {
      const el = audioRef.current;
      if (el) {
        el.pause();
        el.removeAttribute("src");
        el.load();
      }
    };
  }, [src]);

  const togglePlay = () => {
    const el = audioRef.current;
    if (!el) return;
    if (el.paused) void el.play();
    else el.pause();
  };

  const cycleSpeed = () => setSpeedIdx((i) => (i + 1) % SPEEDS.length);
  const speed = SPEEDS[speedIdx] ?? 1;

  return (
    <div className="audio-player">
      <audio
        ref={audioRef}
        src={src}
        preload="metadata"
        onPlay={() => setPlaying(true)}
        onPause={() => setPlaying(false)}
        onEnded={() => setPlaying(false)}
        onTimeUpdate={(e) => setTime(e.currentTarget.currentTime)}
        onLoadedMetadata={(e) => setDuration(e.currentTarget.duration)}
      />
      <button
        type="button"
        className="icon-btn audio-play"
        aria-label={playing ? t("audio.pause") : t("audio.play")}
        onClick={togglePlay}
      >
        {playing ? <Pause size={16} /> : <Play size={16} />}
      </button>
      <input
        type="range"
        className="audio-seek"
        aria-label={t("audio.seek")}
        min={0}
        max={duration > 0 ? duration : 0}
        step={0.1}
        value={Math.min(time, duration || 0)}
        onChange={(e) => {
          const val = Number(e.target.value);
          if (audioRef.current) audioRef.current.currentTime = val;
          setTime(val);
        }}
      />
      <span className="audio-time">{formatDuration(time)} / {formatDuration(duration)}</span>
      <button
        type="button"
        className="audio-speed"
        title={t("audio.speed")}
        aria-label={t("audio.speed")}
        onClick={cycleSpeed}
      >
        {speed}x
      </button>
    </div>
  );
}
