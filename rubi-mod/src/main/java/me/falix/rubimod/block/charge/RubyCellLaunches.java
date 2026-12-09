package me.falix.rubimod.block.charge;

import net.fabricmc.fabric.api.event.lifecycle.v1.ServerTickEvents;
import net.minecraft.world.entity.LivingEntity;

import java.util.Iterator;
import java.util.Map;
import java.util.WeakHashMap;

/**
 * Entities launched by a Ruby Cell take no fall damage from that launch:
 * their fall distance is reset every tick until they land (or a timeout).
 */
public final class RubyCellLaunches {

    /** Give up protecting after this many ticks (e.g. if they land in a cobweb forever). */
    private static final int MAX_TICKS = 400;
    /** Ignore "on ground" for the first few ticks, while they are still leaving the cell. */
    private static final int MIN_TICKS = 5;

    private static final Map<LivingEntity, Integer> LAUNCHED = new WeakHashMap<>();

    private RubyCellLaunches() {}

    public static void track(LivingEntity entity) {
        LAUNCHED.put(entity, 0);
    }

    public static void register() {
        ServerTickEvents.END_SERVER_TICK.register(server -> {
            Iterator<Map.Entry<LivingEntity, Integer>> it = LAUNCHED.entrySet().iterator();
            while (it.hasNext()) {
                Map.Entry<LivingEntity, Integer> entry = it.next();
                LivingEntity entity = entry.getKey();
                int ticks = entry.getValue() + 1;
                if (entity.isRemoved() || ticks > MAX_TICKS) {
                    it.remove();
                    continue;
                }
                entity.resetFallDistance();
                if (ticks > MIN_TICKS && (entity.onGround() || entity.isInWater())) {
                    it.remove();
                } else {
                    entry.setValue(ticks);
                }
            }
        });
    }
}
