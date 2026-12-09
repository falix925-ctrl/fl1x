package me.falix.rubimod.block.resonance;

import me.falix.rubimod.block.charge.RubyCellBlockEntity;
import me.falix.rubimod.block.entity.ModBlockEntities;
import me.falix.rubimod.resonance.ResonanceMotion;
import me.falix.rubimod.sound.ModSounds;
import net.minecraft.core.BlockPos;
import net.minecraft.core.Direction;
import net.minecraft.core.particles.DustParticleOptions;
import net.minecraft.server.level.ServerLevel;
import net.minecraft.sounds.SoundSource;
import net.minecraft.util.Mth;
import net.minecraft.world.entity.Entity;
import net.minecraft.world.entity.EntitySelector;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.entity.BlockEntity;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.phys.AABB;
import org.joml.Vector3f;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Server-side resonance detection.
 *
 * <p>Every {@link #SCAN_INTERVAL} ticks the sensor looks at entities standing
 * on its top face and measures their movement with {@link ResonanceMotion}.
 * An entity standing still on the sensor gives no signal.
 *
 * <p>Output: rises instantly to the measured level, otherwise decays by one
 * level per scan (peak-hold).
 */
public class ResonanceSensorBlockEntity extends BlockEntity {

    // ---- Tuning (proposed values; adjust freely) ----
    /** An entity counts as "on" the sensor when its feet are within this height above the top face (covers carpets, rails). */
    public static final double CONTACT_HEIGHT = 0.1;
    /** Entities are tracked this many blocks above the sensor so a landing can be measured from the fall before it. */
    public static final double TRACK_HEIGHT = 4.0;
    /** Ticks between scans. Output also decays by 1 level per scan. */
    public static final int SCAN_INTERVAL = 2;
    /** Charge given to adjacent Ruby Cells per signal level per scan (split between them). */
    public static final int CHARGE_PER_LEVEL = 1;
    /** Signal lost per sensor when conducting through touching sensors (must be at least 1, or loops would never turn off). */
    public static final int CONDUCTION_LOSS = 1;

    private static final DustParticleOptions PARTICLE =
            new DustParticleOptions(new Vector3f(0.88f, 0.07f, 0.24f), 1.0f);

    /** Last observed state per entity id. Transient: rebuilt after a reload. */
    private final Map<Integer, ResonanceMotion.Sample> samples = new HashMap<>();
    private int tickCounter;
    /** This sensor's own detected level (peak-held), before conduction from neighbours. */
    private int ownLevel;

    public ResonanceSensorBlockEntity(BlockPos pos, BlockState state) {
        super(ModBlockEntities.RESONANCE_SENSOR, pos, state);
    }

    public static void serverTick(Level level, BlockPos pos, BlockState state, ResonanceSensorBlockEntity sensor) {
        if (++sensor.tickCounter < SCAN_INTERVAL) {
            return;
        }
        sensor.tickCounter = 0;

        int measured = sensor.scan(level, pos);
        if (measured > 0) {
            chargeAdjacentCells(level, pos, measured);
        }
        int previousOwn = sensor.ownLevel;
        sensor.ownLevel = Math.max(measured, previousOwn - 1);

        if (sensor.ownLevel > previousOwn && level instanceof ServerLevel serverLevel) {
            if (previousOwn == 0) {
                level.playSound(null, pos, ModSounds.RESONANCE_SENSOR_RESONATE, SoundSource.BLOCKS,
                        0.3f + 0.04f * sensor.ownLevel, 0.7f + 0.06f * sensor.ownLevel);
            }
            serverLevel.sendParticles(PARTICLE, pos.getX() + 0.5, pos.getY() + 1.05, pos.getZ() + 0.5,
                    1 + (sensor.ownLevel - previousOwn) / 3, 0.3, 0.05, 0.3, 0.0);
        }
        sensor.updateOutput(level, pos, state);
    }

    /**
     * Output = the stronger of this sensor's own detection and the strongest
     * touching sensor minus {@link #CONDUCTION_LOSS}, so signals travel through
     * chains of sensors like redstone dust. Called on every scan and whenever
     * a neighbour changes, so the signal spreads within the same tick.
     */
    public void updateOutput(Level level, BlockPos pos, BlockState state) {
        int neighbour = 0;
        for (Direction direction : Direction.values()) {
            BlockState other = level.getBlockState(pos.relative(direction));
            if (other.getBlock() instanceof ResonanceSensorBlock) {
                neighbour = Math.max(neighbour, other.getValue(ResonanceSensorBlock.POWER));
            }
        }
        int next = Math.max(ownLevel, neighbour - CONDUCTION_LOSS);
        if (next != state.getValue(ResonanceSensorBlock.POWER)) {
            level.setBlock(pos, state.setValue(ResonanceSensorBlock.POWER, next), Block.UPDATE_ALL);
        }
    }

    /**
     * Converts this scan's measured resonance (not the held/decaying output)
     * into charge, split evenly between touching Ruby Cells so adding more
     * cells does not create extra energy.
     */
    private static void chargeAdjacentCells(Level level, BlockPos pos, int measured) {
        List<RubyCellBlockEntity> cells = new ArrayList<>(6);
        for (Direction direction : Direction.values()) {
            if (level.getBlockEntity(pos.relative(direction)) instanceof RubyCellBlockEntity cell) {
                cells.add(cell);
            }
        }
        if (cells.isEmpty()) {
            return;
        }
        int share = Math.max(1, measured * CHARGE_PER_LEVEL / cells.size());
        for (RubyCellBlockEntity cell : cells) {
            cell.addCharge(share);
        }
    }

    private int scan(Level level, BlockPos pos) {
        double top = pos.getY() + 1.0;
        // Column above the top face: tracked so landings have a previous (airborne) sample.
        AABB tracked = new AABB(pos.getX(), top, pos.getZ(), pos.getX() + 1.0, top + TRACK_HEIGHT, pos.getZ() + 1.0);
        List<Entity> entities = level.getEntities((Entity) null, tracked, EntitySelector.NO_SPECTATORS);

        Map<Integer, ResonanceMotion.Sample> seen = new HashMap<>();
        double best = 0.0;

        for (Entity entity : entities) {
            ResonanceMotion.Sample previous = samples.get(entity.getId());
            ResonanceMotion.Sample now = ResonanceMotion.sample(entity, previous, SCAN_INTERVAL);
            seen.put(entity.getId(), now);

            // Need two samples to measure movement; passengers move with (and are counted via) their vehicle.
            if (previous == null || entity.isPassenger()) {
                continue;
            }

            // Only entities standing on the top face count (feet at the top, hitbox overlapping the block).
            double feet = entity.getBoundingBox().minY;
            if (feet < top - 1.0E-3 || feet > top + CONTACT_HEIGHT) {
                continue;
            }

            best = Math.max(best, ResonanceMotion.strength(entity, previous, now, SCAN_INTERVAL));
        }

        samples.clear();
        samples.putAll(seen);

        return Mth.clamp((int) Math.round(best / ResonanceMotion.REFERENCE_STRENGTH * 15.0), 0, 15);
    }
}
