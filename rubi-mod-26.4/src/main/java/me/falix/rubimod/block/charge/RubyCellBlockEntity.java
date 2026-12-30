package me.falix.rubimod.block.charge;

import me.falix.rubimod.block.entity.ModBlockEntities;
import me.falix.rubimod.item.charge.RubyCharge;
import me.falix.rubimod.resonance.ResonanceMotion;
import me.falix.rubimod.sound.ModSounds;
import net.minecraft.core.BlockPos;
import net.minecraft.core.particles.DustParticleOptions;
import net.minecraft.network.chat.Component;
import net.minecraft.network.protocol.game.ClientboundSetEntityMotionPacket;
import net.minecraft.server.level.ServerLevel;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.sounds.SoundEvents;
import net.minecraft.sounds.SoundSource;
import net.minecraft.util.Mth;
import net.minecraft.world.entity.Entity;
import net.minecraft.world.entity.EntitySelector;
import net.minecraft.world.entity.LivingEntity;
import net.minecraft.world.entity.vehicle.minecart.AbstractMinecart;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.Block;
import net.minecraft.world.level.block.entity.BlockEntity;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.phys.AABB;
import net.minecraft.world.level.storage.ValueInput;
import net.minecraft.world.level.storage.ValueOutput;
import net.minecraft.world.phys.Vec3;

import java.util.List;

/**
 * Charge storage and release.
 *
 * <ul>
 *   <li><b>Charging:</b> {@link #addCharge(int)}, called by adjacent Resonance Sensors.</li>
 *   <li><b>Decay:</b> 1 unit every {@link #TICKS_PER_DECAY} ticks, following world time
 *       (a cell in an unloaded chunk has still faded when it loads again).</li>
 *   <li><b>Release</b> (front-face pulse, or the side-input timer) empties the cell and
 *       spends the charge on what is around it:
 *       entities on top are launched (spring); otherwise minecarts beside it are boosted;
 *       otherwise the charge is simply spent. Every release also pulses the back face.</li>
 *   <li><b>Tool recharge:</b> right-click with a Ruby tool; half the charge taken is lost.</li>
 * </ul>
 * Every conversion loses charge, so movement loops always run down.
 */
public class RubyCellBlockEntity extends BlockEntity {

    // ---- Tuning (proposed values; adjust freely) ----
    /** Maximum stored charge. */
    public static final int CAPACITY = 1000;
    /** Game ticks per unit of charge lost. 40 = 0.5 units/s, so a full cell fades in about 33 min. */
    public static final int TICKS_PER_DECAY = 40;
    /** How often (ticks) the cell applies decay, reads its timer input and refreshes its stage/comparator. */
    private static final int UPDATE_INTERVAL = 10;

    /** Spring: charge needed to launch a player-sized entity 1 block high (bigger entities need more). */
    public static final double SPRING_CHARGE_PER_BLOCK = 60.0;
    /** Spring: maximum launch height in blocks. */
    public static final double SPRING_MAX_HEIGHT = 16.0;
    /** Cart boost: charge per 0.1 blocks/tick of added speed (vanilla rail top speed is 0.4). */
    public static final double CART_CHARGE_PER_TENTH = 25.0;
    /** Cart boost: the cart's speed after a boost never exceeds this (blocks/tick). */
    public static final double CART_MAX_SPEED = 0.8;
    /** Tool recharge: fraction of the charge taken from the cell that reaches the tool. */
    public static final double RECHARGE_EFFICIENCY = 0.5;

    private static final DustParticleOptions PARTICLE =
            new DustParticleOptions(0xE0123D, 1.2f);

    private int charge;
    /** World time up to which decay has already been applied. */
    private long decayClock;
    /** Ticks counted towards the next automatic release (not saved). */
    private int timer;
    /** Strength of the current back-face pulse (not saved). */
    private int pulseStrength = 15;
    /** Last comparator value we notified neighbours about (not saved). */
    private int lastComparator = -1;

    public RubyCellBlockEntity(BlockPos pos, BlockState state) {
        super(ModBlockEntities.RUBY_CELL, pos, state);
    }

    public int getCharge() {
        return charge;
    }

    public int getPulseStrength() {
        return pulseStrength;
    }

    public int getComparatorOutput() {
        return levelFor(charge);
    }

    private static int levelFor(int amount) {
        return amount <= 0 ? 0 : Math.max(1, Mth.ceil(amount * 15.0 / CAPACITY));
    }

    public static void serverTick(Level level, BlockPos pos, BlockState state, RubyCellBlockEntity cell) {
        if (level.getGameTime() % UPDATE_INTERVAL != 0) {
            return;
        }
        if (cell.charge > 0) {
            cell.applyDecay(level.getGameTime());
            cell.refresh();
        }

        // Side input N (1-15) = release automatically every N seconds.
        int interval = RubyCellBlock.sideInput(level, pos, state);
        if (interval <= 0) {
            cell.timer = 0;
            return;
        }
        cell.timer += UPDATE_INTERVAL;
        if (cell.timer >= interval * 20) {
            cell.release();
        }
    }

    /** Adds charge (clamped to capacity). Returns the amount actually stored. */
    public int addCharge(int amount) {
        if (level == null || amount <= 0) {
            return 0;
        }
        if (charge <= 0) {
            decayClock = level.getGameTime(); // start fading from now, not from when it last emptied
        } else {
            applyDecay(level.getGameTime());
        }
        int stored = Math.min(amount, CAPACITY - charge);
        if (stored > 0) {
            charge += stored;
            refresh();
        }
        return stored;
    }

    /** Empties the cell and spends the charge on its surroundings. Pulses the back face. */
    public void release() {
        timer = 0;
        if (!(level instanceof ServerLevel serverLevel)) {
            return;
        }
        applyDecay(level.getGameTime());
        if (charge <= 0) {
            return;
        }
        int released = charge;
        charge = 0;
        refresh();

        if (!launchEntitiesOnTop(released)) {
            boostAdjacentCarts(released);
        }

        pulseStrength = levelFor(released);
        BlockState state = getBlockState();
        if (state.getBlock() instanceof RubyCellBlock block) {
            block.startPulse(level, worldPosition, state);
        }

        float fraction = (float) released / CAPACITY;
        level.playSound(null, worldPosition, ModSounds.RUBY_CELL_DISCHARGE, SoundSource.BLOCKS,
                0.5f + 0.5f * fraction, 0.8f + 0.4f * fraction);
        serverLevel.sendParticles(PARTICLE, worldPosition.getX() + 0.5, worldPosition.getY() + 0.5,
                worldPosition.getZ() + 0.5, 4 + (int) (fraction * 20), 0.4, 0.4, 0.4, 0.0);
    }

    /** Spring: launches everything standing on the top face, sharing the charge. Returns false if nothing was there. */
    private boolean launchEntitiesOnTop(int released) {
        double top = worldPosition.getY() + 1.0;
        AABB area = new AABB(worldPosition.getX(), top, worldPosition.getZ(),
                worldPosition.getX() + 1.0, top + 0.25, worldPosition.getZ() + 1.0);
        List<Entity> entities = level.getEntities((Entity) null, area,
                e -> EntitySelector.NO_SPECTATORS.test(e) && !e.isPassenger()
                        && e.getBoundingBox().minY >= top - 1.0E-3 && e.getBoundingBox().minY <= top + 0.25);
        if (entities.isEmpty()) {
            return false;
        }
        double share = (double) released / entities.size();
        for (Entity entity : entities) {
            double height = Math.min(SPRING_MAX_HEIGHT, share / (SPRING_CHARGE_PER_BLOCK * ResonanceMotion.massFactor(entity)));
            double vy = velocityForHeight(height);
            Vec3 motion = entity.getDeltaMovement();
            entity.setDeltaMovement(motion.x, Math.max(motion.y, vy), motion.z);
            entity.setOnGround(false);
            entity.needsSync = true; // sends the new velocity to clients tracking the entity
            if (entity instanceof ServerPlayer player) {
                // Players simulate their own movement, so the launched player must be told explicitly.
                player.connection.send(new ClientboundSetEntityMotionPacket(player));
            }
            if (entity instanceof LivingEntity living) {
                RubyCellLaunches.track(living);
            }
        }
        level.playSound(null, worldPosition, SoundEvents.SLIME_JUMP, SoundSource.BLOCKS, 0.8f, 1.4f);
        return true;
    }

    /** Cart boost: pushes minecarts on the blocks beside the cell along their direction of travel. */
    private void boostAdjacentCarts(int released) {
        AABB area = new AABB(worldPosition).inflate(1.0, 0.0, 1.0);
        List<AbstractMinecart> carts = level.getEntitiesOfClass(AbstractMinecart.class, area, Entity::isAlive);
        if (carts.isEmpty()) {
            return;
        }
        double share = (double) released / carts.size();
        double added = share / CART_CHARGE_PER_TENTH * 0.1;
        Vec3 center = Vec3.atCenterOf(worldPosition);
        for (AbstractMinecart cart : carts) {
            Vec3 motion = cart.getDeltaMovement();
            Vec3 horizontal = new Vec3(motion.x, 0, motion.z);
            Vec3 direction;
            if (horizontal.lengthSqr() > 1.0E-4) {
                direction = horizontal.normalize();
            } else {
                // Standing still: push it away from the cell along the main axis.
                Vec3 away = cart.position().subtract(center);
                direction = Math.abs(away.x) >= Math.abs(away.z)
                        ? new Vec3(Math.signum(away.x), 0, 0) : new Vec3(0, 0, Math.signum(away.z));
                if (direction.lengthSqr() == 0) {
                    continue;
                }
            }
            double speed = Math.min(CART_MAX_SPEED, horizontal.length() + added);
            cart.setDeltaMovement(direction.x * speed, motion.y, direction.z * speed);
        }
    }

    /** Initial upward speed (blocks/tick) that reaches {@code height} blocks under vanilla gravity and drag. */
    private static double velocityForHeight(double height) {
        double low = 0.0, high = 4.0;
        for (int i = 0; i < 20; i++) {
            double mid = (low + high) / 2;
            if (apex(mid) < height) {
                low = mid;
            } else {
                high = mid;
            }
        }
        return high;
    }

    private static double apex(double velocity) {
        double y = 0.0;
        for (int tick = 0; tick < 200 && velocity > 0; tick++) {
            y += velocity;
            velocity = (velocity - 0.08) * 0.98;
        }
        return y;
    }

    /** Moves charge into a Ruby tool; only {@link #RECHARGE_EFFICIENCY} of what leaves the cell arrives. */
    public void rechargeTool(ServerPlayer player, ItemStack tool) {
        if (level == null) {
            return;
        }
        applyDecay(level.getGameTime());
        if (charge <= 0) {
            player.sendOverlayMessage(Component.translatable("message.rubi-mod.cell_empty"));
            return;
        }
        int space = RubyCharge.CAPACITY - RubyCharge.get(tool, level);
        if (space <= 0) {
            player.sendOverlayMessage(Component.translatable("message.rubi-mod.tool_full"));
            return;
        }
        int taken = Math.min(charge, (int) Math.ceil(space / RECHARGE_EFFICIENCY));
        int gained = Math.min(space, (int) (taken * RECHARGE_EFFICIENCY));
        if (gained <= 0) {
            player.sendOverlayMessage(Component.translatable("message.rubi-mod.cell_empty"));
            return;
        }
        charge -= taken;
        refresh();
        RubyCharge.add(tool, level, gained);

        player.sendOverlayMessage(Component.translatable("message.rubi-mod.cell_recharge", gained, taken - gained));
        level.playSound(null, worldPosition, SoundEvents.AMETHYST_BLOCK_CHIME, SoundSource.BLOCKS, 1.0f, 1.2f);
        if (level instanceof ServerLevel serverLevel) {
            serverLevel.sendParticles(PARTICLE, worldPosition.getX() + 0.5, worldPosition.getY() + 1.1,
                    worldPosition.getZ() + 0.5, 6, 0.3, 0.1, 0.3, 0.0);
        }
    }

    private void applyDecay(long now) {
        long elapsed = now - decayClock;
        if (elapsed < TICKS_PER_DECAY) {
            return;
        }
        long lost = elapsed / TICKS_PER_DECAY;
        decayClock += lost * TICKS_PER_DECAY;
        charge = (int) Math.max(0, charge - lost);
    }

    /** Syncs block-state stage and comparator only when they actually change. */
    private void refresh() {
        if (level == null) {
            return;
        }
        setChanged();

        BlockState state = getBlockState();
        int stage = stageFor(charge);
        if (state.getValue(RubyCellBlock.CHARGE) != stage) {
            level.setBlock(worldPosition, state.setValue(RubyCellBlock.CHARGE, stage), Block.UPDATE_ALL);
        }

        int comparator = getComparatorOutput();
        if (comparator != lastComparator) {
            lastComparator = comparator;
            level.updateNeighbourForOutputSignal(worldPosition, getBlockState().getBlock());
        }
    }

    private static int stageFor(int charge) {
        if (charge <= 0) {
            return 0;
        }
        return Math.min(4, 1 + (charge - 1) * 4 / CAPACITY);
    }

    @Override
    protected void saveAdditional(ValueOutput output) {
        super.saveAdditional(output);
        output.putInt("charge", charge);
        output.putLong("decay_clock", decayClock);
    }

    @Override
    protected void loadAdditional(ValueInput input) {
        super.loadAdditional(input);
        charge = Math.clamp(input.getIntOr("charge", 0), 0, CAPACITY);
        decayClock = input.getLongOr("decay_clock", 0L);
    }
}
