package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import net.fabricmc.fabric.api.event.player.PlayerBlockBreakEvents;
import net.minecraft.core.BlockPos;
import net.minecraft.core.Direction;
import net.minecraft.network.chat.Component;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.world.entity.LivingEntity;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.state.BlockState;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.function.Predicate;

/**
 * Shared logic for charged Ruby tool abilities.
 *
 * <p>Abilities run on the server only, are skipped while the player sneaks
 * (sneak = use the tool normally), spend charge per extra block, and break
 * extra blocks through the normal player block-breaking path, so drops,
 * enchantments (Fortune, Silk Touch), durability and protection mods all apply.
 */
public final class RubyAbilities {

    // ---- Tuning (proposed values; adjust freely) ----
    public static final int VEIN_COST_PER_BLOCK = 15;
    public static final int VEIN_MAX_BLOCKS = 32;
    public static final int TREE_COST_PER_LOG = 5;
    public static final int TREE_MAX_LOGS = 96;
    public static final int AREA_COST_PER_BLOCK = 5;

    /** Prevents abilities from re-triggering on the extra blocks they break. */
    private static boolean running;

    private RubyAbilities() {}

    /**
     * Hooks automatic block-break abilities into Fabric's block-break event.
     * Unlike {@code Item.mineBlock}, this event also fires in creative mode.
     */
    public static void register() {
        PlayerBlockBreakEvents.AFTER.register((level, player, pos, state, blockEntity) -> {
            if (running || level.isClientSide || !(player instanceof ServerPlayer serverPlayer)
                    || serverPlayer.isShiftKeyDown()) {
                return;
            }
            ItemStack tool = serverPlayer.getMainHandItem();
            if (tool.getItem() instanceof RubyBreakAbility ability) {
                ability.onBlockBroken(tool, serverPlayer, level, pos, state);
            }
        });
    }

    /**
     * Breaks {@code targets} in order with the player's held tool while charge
     * lasts. Stops if the tool breaks. Returns how many blocks were broken.
     */
    public static int breakBlocks(ServerPlayer player, ItemStack tool, List<BlockPos> targets, int costPerBlock) {
        Level level = player.level();
        int broken = 0;
        running = true;
        try {
            for (BlockPos target : targets) {
                if (tool.isEmpty() || player.getMainHandItem() != tool) {
                    break;
                }
                if (!RubyCharge.trySpend(tool, level, costPerBlock)) {
                    break;
                }
                if (player.gameMode.destroyBlock(target)) {
                    broken++;
                } else {
                    RubyCharge.add(tool, level, costPerBlock); // refund: block could not be broken
                }
            }
        } finally {
            running = false;
        }
        return broken;
    }

    /**
     * Connected blocks matching {@code match}, flood-filled from {@code origin}
     * through all 26 neighbours, nearest first, excluding the origin itself.
     */
    public static List<BlockPos> connected(Level level, BlockPos origin, Predicate<BlockState> match, int max) {
        List<BlockPos> found = new ArrayList<>();
        Set<BlockPos> visited = new HashSet<>();
        ArrayDeque<BlockPos> queue = new ArrayDeque<>();
        visited.add(origin);
        queue.add(origin);
        while (!queue.isEmpty() && found.size() < max) {
            BlockPos current = queue.poll();
            for (BlockPos next : BlockPos.betweenClosed(current.offset(-1, -1, -1), current.offset(1, 1, 1))) {
                if (found.size() >= max) {
                    break;
                }
                BlockPos immutable = next.immutable();
                if (!visited.add(immutable)) {
                    continue;
                }
                if (match.test(level.getBlockState(immutable))) {
                    found.add(immutable);
                    queue.add(immutable);
                }
            }
        }
        return found;
    }

    /** The 8 positions around {@code center} in the plane facing the player's look direction. */
    public static List<BlockPos> planeAround(BlockPos center, LivingEntity entity) {
        Direction.Axis axis = Direction.getNearest(entity.getLookAngle().x, entity.getLookAngle().y, entity.getLookAngle().z).getAxis();
        List<BlockPos> positions = new ArrayList<>(8);
        for (int a = -1; a <= 1; a++) {
            for (int b = -1; b <= 1; b++) {
                if (a == 0 && b == 0) {
                    continue;
                }
                positions.add(switch (axis) {
                    case X -> center.offset(0, a, b);
                    case Y -> center.offset(a, 0, b);
                    case Z -> center.offset(a, b, 0);
                });
            }
        }
        return positions;
    }

    public static void notEnoughCharge(ServerPlayer player, int needed) {
        player.displayClientMessage(Component.translatable("message.rubi-mod.not_enough_charge", needed), true);
    }
}
