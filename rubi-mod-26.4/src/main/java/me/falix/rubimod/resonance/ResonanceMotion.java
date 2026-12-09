package me.falix.rubimod.resonance;

import net.minecraft.util.Mth;
import net.minecraft.world.entity.Entity;
import net.minecraft.world.entity.vehicle.minecart.AbstractMinecart;
import net.minecraft.world.phys.Vec3;
import org.jetbrains.annotations.Nullable;

/**
 * Shared resonance rules: how strongly an entity's physical movement
 * resonates between two samples. Used by the Resonance Sensor and by Ruby
 * tool charging so both follow exactly the same rules.
 *
 * <ul>
 *   <li>moving while touching the ground (walking, running, rolling minecarts),</li>
 *   <li>moving while in water (swimming),</li>
 *   <li>landing after a fall or jump (impact proportional to fall speed).</li>
 * </ul>
 * Movement through the air does not resonate; standing still gives nothing.
 */
public final class ResonanceMotion {

    // ---- Tuning (proposed values; adjust freely) ----
    /** Strength (blocks/tick, mass 1) treated as "full" resonance. ~ sprinting player. */
    public static final double REFERENCE_STRENGTH = 0.28;
    /** Multiplier applied to landing impact speed (blocks/tick). */
    public static final double IMPACT_FACTOR = 1.0;
    /** Multiplier for movement in water. */
    public static final double SWIM_FACTOR = 1.5;
    /** Multiplier while the entity is sneaking / stepping carefully. */
    public static final double SNEAK_FACTOR = 0.3;
    /** Per-tick movements below this are treated as standing still. */
    public static final double MIN_MOTION = 0.01;
    /** Per-tick displacements above this are treated as teleports and ignored. */
    public static final double MAX_MOTION = 4.0;
    /** Hitbox volume of a player; mass factor = sqrt(volume / this). */
    private static final double REFERENCE_VOLUME = 0.6 * 0.6 * 1.8;
    private static final double MIN_MASS = 0.1;
    private static final double MAX_MASS = 3.0;

    /** One observation of an entity. */
    public record Sample(Vec3 pos, boolean onGround, double downSpeed) {}

    private ResonanceMotion() {}

    /** Takes a new sample; {@code interval} is the number of ticks since {@code previous}. */
    public static Sample sample(Entity entity, @Nullable Sample previous, int interval) {
        Vec3 now = entity.position();
        double downSpeed = previous == null ? 0.0 : Math.max(0.0, (previous.pos.y - now.y) / interval);
        return new Sample(now, entity.onGround(), downSpeed);
    }

    /** Movement score in blocks/tick (before mass), or 0 when the movement does not resonate. */
    public static double motionScore(Entity entity, Sample previous, Sample now, int interval) {
        Vec3 delta = now.pos.subtract(previous.pos).scale(1.0 / interval);
        if (delta.length() > MAX_MOTION) {
            return 0.0; // teleport, respawn, etc.
        }
        double horizontal = Math.sqrt(delta.x * delta.x + delta.z * delta.z);

        double score = 0.0;
        if (entity.onGround() || entity instanceof AbstractMinecart) {
            score = horizontal;
        } else if (entity.isInWater()) {
            score = (horizontal + Math.abs(delta.y)) * SWIM_FACTOR;
        }

        // Landing impact: was airborne at the previous sample, grounded now.
        if (now.onGround && !previous.onGround) {
            score = Math.max(score, Math.max(previous.downSpeed, now.downSpeed) * IMPACT_FACTOR);
        }

        if (entity.isSteppingCarefully()) {
            score *= SNEAK_FACTOR;
        }
        return score < MIN_MOTION ? 0.0 : score;
    }

    public static double massFactor(Entity entity) {
        double volume = entity.getBbWidth() * entity.getBbWidth() * entity.getBbHeight();
        return Math.clamp(Math.sqrt(volume / REFERENCE_VOLUME), MIN_MASS, MAX_MASS);
    }

    /** Full resonance strength (movement x mass). */
    public static double strength(Entity entity, Sample previous, Sample now, int interval) {
        return motionScore(entity, previous, now, interval) * massFactor(entity);
    }
}
