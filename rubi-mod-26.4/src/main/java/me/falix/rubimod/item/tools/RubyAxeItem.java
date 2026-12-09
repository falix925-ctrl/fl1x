package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import net.minecraft.core.BlockPos;
import net.minecraft.core.Direction;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.tags.BlockTags;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.LeavesBlock;
import net.minecraft.world.level.block.state.BlockState;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

/**
 * Charged ability (automatic): breaking a log of a natural tree fells the
 * whole tree, top first. A tree counts as natural only if it touches
 * non-player-placed leaves, so log builds are left alone.
 * Stripping logs (right-click) comes from the axe item properties.
 */
public class RubyAxeItem extends RubyToolItem implements RubyBreakAbility {

    public RubyAxeItem(Item.Properties properties) {
        super(properties);
    }

    @Override
    public void onBlockBroken(ItemStack stack, ServerPlayer player, Level level, BlockPos pos, BlockState state) {
        if (state.is(BlockTags.LOGS) && RubyCharge.get(stack, level) >= RubyAbilities.TREE_COST_PER_LOG) {
            List<BlockPos> logs = RubyAbilities.connected(level, pos, s -> s.is(BlockTags.LOGS), RubyAbilities.TREE_MAX_LOGS);
            if (!logs.isEmpty() && touchesNaturalLeaves(level, logs)) {
                logs = new ArrayList<>(logs);
                logs.sort(Comparator.comparingInt((BlockPos p) -> p.getY()).reversed());
                RubyAbilities.breakBlocks(player, stack, logs, RubyAbilities.TREE_COST_PER_LOG);
            }
        }
    }

    private static boolean touchesNaturalLeaves(Level level, List<BlockPos> logs) {
        for (BlockPos log : logs) {
            for (Direction direction : Direction.values()) {
                BlockState neighbour = level.getBlockState(log.relative(direction));
                if (neighbour.hasProperty(LeavesBlock.PERSISTENT) && !neighbour.getValue(LeavesBlock.PERSISTENT)) {
                    return true;
                }
            }
        }
        return false;
    }
}
