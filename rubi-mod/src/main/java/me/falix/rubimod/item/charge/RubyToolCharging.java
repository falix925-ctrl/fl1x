package me.falix.rubimod.item.charge;

import me.falix.rubimod.resonance.ResonanceMotion;
import net.fabricmc.fabric.api.event.lifecycle.v1.ServerTickEvents;
import net.minecraft.resources.ResourceKey;
import net.minecraft.server.MinecraftServer;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.sounds.SoundEvents;
import net.minecraft.sounds.SoundSource;
import net.minecraft.world.entity.player.Inventory;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.Level;

import java.util.HashMap;
import java.util.Map;
import java.util.UUID;

/**
 * Charges the Ruby tool a player holds in their main hand from that player's
 * physical movement, using the same rules as the Resonance Sensor.
 *
 * <p>Bounded work: only online players are sampled (every {@link #SAMPLE_INTERVAL}
 * ticks); charge is written to the stack every {@link #FLUSH_INTERVAL} ticks to
 * keep inventory sync traffic low.
 */
public final class RubyToolCharging {

    // ---- Tuning (proposed values; adjust freely) ----
    public static final int SAMPLE_INTERVAL = 2;
    public static final int FLUSH_INTERVAL = 20;
    /** Charge per sample at reference strength (sprinting). Walking ~ 98/s, sprinting ~ 125/s. */
    public static final double GAIN_AT_REFERENCE = 12.5;
    /** Cap on a single sample (big landings), as a multiple of the reference strength. */
    public static final double MAX_STRENGTH_RATIO = 1.5;

    private record Track(ResourceKey<Level> dimension, ResonanceMotion.Sample sample) {}

    private static final Map<UUID, Track> TRACKS = new HashMap<>();
    /** Charge earned but not yet written to the held stack. */
    private static final Map<UUID, Double> PENDING = new HashMap<>();
    /** Players whose last sample resonated (used by the Ruby Sword pulse). */
    private static final Map<UUID, Long> LAST_MOVED = new HashMap<>();

    private static int tickCounter;

    private RubyToolCharging() {}

    public static void register() {
        ServerTickEvents.END_SERVER_TICK.register(RubyToolCharging::onServerTick);
    }

    /** True if the player physically moved (resonated) within the last second. */
    public static boolean recentlyMoved(ServerPlayer player) {
        Long tick = LAST_MOVED.get(player.getUUID());
        return tick != null && player.serverLevel().getGameTime() - tick <= 20;
    }

    private static void onServerTick(MinecraftServer server) {
        tickCounter++;
        boolean sample = tickCounter % SAMPLE_INTERVAL == 0;
        boolean flush = tickCounter % FLUSH_INTERVAL == 0;
        if (!sample && !flush) {
            return;
        }

        Map<UUID, Track> seen = new HashMap<>();
        for (ServerPlayer player : server.getPlayerList().getPlayers()) {
            UUID id = player.getUUID();
            if (sample) {
                Track track = sampleMovement(player);
                if (track != null) {
                    seen.put(id, track);
                }
            }
            if (flush) {
                flush(player);
            }
        }

        if (sample) {
            TRACKS.clear();
            TRACKS.putAll(seen);
        }
        if (flush) {
            // Forget players who logged out.
            PENDING.keySet().retainAll(TRACKS.keySet());
            LAST_MOVED.keySet().retainAll(TRACKS.keySet());
        }
    }

    private static Track sampleMovement(ServerPlayer player) {
        if (player.isSpectator() || player.isPassenger()) {
            return null;
        }
        UUID id = player.getUUID();
        ResourceKey<Level> dimension = player.level().dimension();
        Track previous = TRACKS.get(id);
        ResonanceMotion.Sample prevSample = previous != null && previous.dimension == dimension ? previous.sample : null;
        ResonanceMotion.Sample now = ResonanceMotion.sample(player, prevSample, SAMPLE_INTERVAL);

        if (prevSample != null) {
            double strength = ResonanceMotion.strength(player, prevSample, now, SAMPLE_INTERVAL);
            if (strength > 0) {
                LAST_MOVED.put(id, player.serverLevel().getGameTime());
                if (player.getMainHandItem().getItem() instanceof RubyChargeable) {
                    double ratio = Math.min(MAX_STRENGTH_RATIO, strength / ResonanceMotion.REFERENCE_STRENGTH);
                    PENDING.merge(id, ratio * GAIN_AT_REFERENCE, Double::sum);
                }
            }
        }
        return new Track(dimension, now);
    }

    private static void flush(ServerPlayer player) {
        Level level = player.level();
        UUID id = player.getUUID();

        // Add earned charge to the held tool (if still holding one).
        Double pending = PENDING.remove(id);
        ItemStack held = player.getMainHandItem();
        if (pending != null && pending >= 1.0 && held.getItem() instanceof RubyChargeable) {
            int before = RubyCharge.get(held, level);
            int after = RubyCharge.add(held, level, (int) Math.floor(pending));
            if (before < RubyCharge.CAPACITY && after >= RubyCharge.CAPACITY) {
                level.playSound(null, player.getX(), player.getY(), player.getZ(),
                        SoundEvents.AMETHYST_BLOCK_CHIME, SoundSource.PLAYERS, 0.8f, 1.4f);
            }
        }

        // Refresh stored values (decay) on carried tools so tooltips stay current.
        Inventory inventory = player.getInventory();
        for (int slot = 0; slot < inventory.getContainerSize(); slot++) {
            ItemStack stack = inventory.getItem(slot);
            RubyCharge stored = stack.get(ModDataComponents.RUBY_CHARGE);
            if (stored != null) {
                int current = RubyCharge.get(stack, level);
                if (current != stored.amount()) {
                    RubyCharge.set(stack, level, current);
                }
            }
        }
    }
}
